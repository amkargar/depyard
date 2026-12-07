"""Opt-in real upstream smoke test for the production server and native clients.

Build backend first, then set DEPYARD_TEST_SERVER_BIN and run this file with
Python (pip), npm and Go on PATH. DEPYARD_TEST_MONGO_URI enables persistence and
restart checks; otherwise this uses isolated in-memory metadata. It never uses
an existing Depyard installation or a package manager's normal cache.
"""
import http.cookiejar
import json
import os
from pathlib import Path
import shutil
import socket
import subprocess
import sys
import tempfile
import time
import urllib.error
import urllib.request


def main():
    binary = os.environ["DEPYARD_TEST_SERVER_BIN"]
    with tempfile.TemporaryDirectory(prefix="depyard-clients-") as temporary:
        work = Path(temporary)
        with socket.socket() as sock:
            sock.bind(("127.0.0.1", 0))
            port = sock.getsockname()[1]
        base = f"http://127.0.0.1:{port}"
        password = "isolated-native-client-test-password"
        env = dict(os.environ, LISTEN_ADDR=f"127.0.0.1:{port}",
                   DATA_DIR=str(work / "data"), ADMIN_PASSWORD=password,
                   SEED_DEFAULT_REGISTRY="false", ENABLE_ROOT_COMPAT_ROUTE="false")
        mongo = os.environ.get("DEPYARD_TEST_MONGO_URI")
        env.update(STORAGE_BACKEND="mongo" if mongo else "memory")
        if mongo:
            env.update(MONGODB_URI=mongo, MONGODB_DATABASE=f"depyard_clients_{time.time_ns()}")
        server_log = (work / "server.log").open("w+")
        process = None
        client = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(http.cookiejar.CookieJar()))

        def request(path, data=None, method=None):
            req = urllib.request.Request(base + path,
                data=json.dumps(data).encode() if data is not None else None,
                headers={"Content-Type": "application/json"}, method=method)
            with client.open(req, timeout=90) as response:
                return json.load(response)

        def start():
            nonlocal process, client
            process = subprocess.Popen([binary], env=env, stdout=server_log, stderr=subprocess.STDOUT)
            for _ in range(150):
                if process.poll() is not None:
                    server_log.seek(0)
                    raise RuntimeError(server_log.read())
                try:
                    urllib.request.urlopen(base + "/healthz", timeout=1).close()
                    break
                except (OSError, urllib.error.URLError):
                    time.sleep(0.1)
            else:
                raise RuntimeError("server did not start")
            client = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(http.cookiejar.CookieJar()))
            request("/api/admin/auth/login", {"username": "admin", "password": password})

        def stop():
            if process and process.poll() is None:
                process.terminate()
                process.wait(timeout=15)

        def run(args, directory, **extra):
            directory.mkdir(parents=True, exist_ok=True)
            result = subprocess.run(args, cwd=directory, env=dict(os.environ, **extra),
                                    text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=240)
            print(result.stdout, flush=True)
            if result.returncode:
                raise RuntimeError(f"client failed: {args}")
            return result.stdout

        try:
            start()
            registries = []
            for kind, upstream in [("goproxy", "https://proxy.golang.org"),
                                   ("pypi", "https://pypi.org/simple"),
                                   ("npm", "https://registry.npmjs.org")]:
                registries.append(request("/api/admin/registries", {
                    "name": kind, "slug": kind, "type": kind, "mode": "proxy",
                    "enabled": True, "visibility": "public", "upstream_url": upstream,
                    "auth_policy": {"allow_anonymous_read": True, "require_auth_publish": True},
                }))
            for phase in ["cold", "warm-offline"]:
                if phase == "warm-offline":
                    if mongo:
                        stop()
                        start()
                    for entry in registries:
                        inst = request("/api/admin/registries/" + entry["id"])
                        inst["upstream_url"] = "http://127.0.0.1:1"
                        request("/api/admin/registries/" + entry["id"], inst, "PUT")
                print(f"=== {phase} ===", flush=True)
                folder = work / phase
                for module in ["github.com/pkg/errors@v0.9.1",
                               "github.com/davecgh/go-spew@v1.1.2-0.20180830191138-d8f796af33cc"]:
                    run([shutil.which("go"), "mod", "download", "-json", module], folder / "go",
                        GOPROXY=base + "/r/goproxy", GONOPROXY="none", GONOSUMDB="*",
                        GOMODCACHE=str(folder / "go-cache"), GOFLAGS="-modcacherw", GOWORK="off")
                # Force a visible progress bar and include a large binary wheel.
                run([sys.executable, "-m", "pip", "--isolated", "download", "--no-cache-dir",
                     "--disable-pip-version-check", "--progress-bar", "on", "--only-binary=:all:",
                     "--index-url", base + "/r/pypi/simple/", "requests==2.32.5", "numpy==2.2.6",
                     "--dest", str(folder / "wheels")], folder / "pip")
                run([shutil.which("npm"), "install", "--ignore-scripts", "--no-audit", "--no-fund",
                     "--registry", base + "/r/npm/", "--cache", str(folder / "npm-cache"),
                     "is-number@7.0.0", "@jridgewell/sourcemap-codec@1.5.0"], folder / "npm")
                run([shutil.which("node"), "-e", "if (!require('is-number')(42)) process.exit(1); require('@jridgewell/sourcemap-codec')"], folder / "npm")
            print("PASS: native Go, pip (dependencies + large wheel), npm (scoped + unscoped), offline cache" +
                  (", MongoDB restart" if mongo else ""), flush=True)
        finally:
            stop()
            server_log.close()


if __name__ == "__main__":
    main()
