package server_test

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestGoClientProxyPseudoVersionAndLatest(t *testing.T) {
	const module = "example.com/demo"
	const version = "v0.0.0-20260102030405-abcdef123456"
	var archive bytes.Buffer
	zw := zip.NewWriter(&archive)
	for name, body := range map[string]string{"go.mod": "module " + module + "\n\ngo 1.20\n", "demo.go": "package demo\n"} {
		f, err := zw.Create(module + "@" + version + "/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = f.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/" + module + "/@v/list": // Go proxies intentionally omit pseudo-versions from list.
		case "/" + module + "/@latest", "/" + module + "/@v/" + version + ".info":
			_ = json.NewEncoder(w).Encode(map[string]string{"Version": version, "Time": "2026-01-02T03:04:05Z"})
		case "/" + module + "/@v/" + version + ".mod":
			fmt.Fprint(w, "module "+module+"\n\ngo 1.20\n")
		case "/" + module + "/@v/" + version + ".zip":
			w.Write(archive.Bytes())
		default:
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()
	srv, _ := newGoProxyHarness(t, upstream.URL)
	for _, query := range []string{version, "latest"} {
		t.Run(query, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("GOPROXY", srv.URL+"/r/go-proxy")
			t.Setenv("GONOSUMDB", "*")
			t.Setenv("GONOPROXY", "none")
			t.Setenv("GOMODCACHE", filepath.Join(dir, "cache"))
			t.Setenv("GOWORK", "off")
			t.Setenv("GOFLAGS", "-modcacherw")
			cmd := exec.Command(filepath.Join(runtime.GOROOT(), "bin", "go"), "mod", "download", "-json", module+"@"+query)
			cmd.Dir = dir
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("go mod download: %v\n%s", err, out)
			}
			if !strings.Contains(string(out), `"Version": "`+version+`"`) {
				t.Fatalf("unexpected result: %s", out)
			}
		})
	}
}
