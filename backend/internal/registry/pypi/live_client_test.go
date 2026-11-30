package pypi_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"

	"github.com/amkargar/depyard/backend/internal/registry"
)

func TestLivePyPIClientDownload(t *testing.T) {
	python := os.Getenv("DEPYARD_TEST_PYTHON")
	if python == "" {
		t.Skip("set DEPYARD_TEST_PYTHON for a live pip download smoke test")
	}
	reg, _, _ := newTestRegistry(t, registry.ModeProxy, "https://pypi.org", nil)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		req = req.WithContext(registry.WithBaseURL(req.Context(), "http://"+req.Host))
		reg.Handler().ServeHTTP(w, req)
	}))
	defer server.Close()
	cmd := exec.Command(python, "-m", "pip", "--isolated", "download", "--disable-pip-version-check", "--no-cache-dir", "--index-url", server.URL+"/simple/", "--dest", t.TempDir(), "requests==2.32.5")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("pip download: %v\n%s", err, output)
	} else {
		t.Log(string(output))
	}
}
