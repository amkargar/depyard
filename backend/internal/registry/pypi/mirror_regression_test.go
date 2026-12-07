package pypi_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/amkargar/depyard/backend/internal/registry"
)

func TestProxyAcceptsYankedReasonsAndDownloadsActiveFile(t *testing.T) {
	for _, yanked := range []any{false, true, "broken release", ""} {
		t.Run(fmt.Sprintf("%T-%v", yanked, yanked), func(t *testing.T) {
			wheel := buildWheel(t, "demo", "2.0", ">=3.8")
			up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				switch req.URL.Path {
				case "/simple/demo/":
					w.Header().Set("Content-Type", "application/vnd.pypi.simple.v1+json")
					_ = json.NewEncoder(w).Encode(map[string]any{
						"name": "demo", "files": []map[string]any{
							{"filename": "demo-1.0-py3-none-any.whl", "yanked": yanked},
							{"filename": "demo-2.0-py3-none-any.whl", "url": "http://" + req.Host + "/files/demo.whl", "yanked": false},
						},
					})
				case "/files/demo.whl":
					_, _ = w.Write(wheel)
				default:
					http.NotFound(w, req)
				}
			}))
			defer up.Close()
			reg, _, _ := newTestRegistry(t, registry.ModeProxy, up.URL, nil)
			rec := doRequest(t, reg, "GET", "/simple/demo/", map[string]string{"Accept": "application/vnd.pypi.simple.v1+json"})
			if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "demo-2.0-py3-none-any.whl") {
				t.Fatalf("index: %d %s", rec.Code, rec.Body.String())
			}
			if reason, ok := yanked.(string); ok && reason != "" && !strings.Contains(rec.Body.String(), reason) {
				t.Fatalf("missing yank reason: %s", rec.Body.String())
			}
			rec = doRequest(t, reg, "GET", "/packages/demo/2.0/demo-2.0-py3-none-any.whl", nil)
			if rec.Code != http.StatusOK || rec.Body.String() != string(wheel) {
				t.Fatalf("download: %d %s", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestProxyDistinguishesUpstreamFailureFromMissingProject(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
		want   int
	}{
		{"missing", 404, "", 404},
		{"unavailable", 503, "unavailable", 502},
		{"invalid-index", 200, "{broken", 502},
	} {
		t.Run(tc.name, func(t *testing.T) {
			up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				w.Header().Set("Content-Type", "application/vnd.pypi.simple.v1+json")
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer up.Close()
			reg, _, _ := newTestRegistry(t, registry.ModeProxy, up.URL, nil)
			rec := doRequest(t, reg, "GET", "/simple/demo/", nil)
			if rec.Code != tc.want {
				t.Fatalf("want %d, got %d: %s", tc.want, rec.Code, rec.Body.String())
			}
		})
	}
}

func TestProxySimpleIndexIncludesEveryFilePage(t *testing.T) {
	files := make([]map[string]any, 1201)
	for i := range files {
		files[i] = map[string]any{"filename": fmt.Sprintf("demo-%d.0-py3-none-any.whl", i)}
	}
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/vnd.pypi.simple.v1+json")
		_ = json.NewEncoder(w).Encode(map[string]any{"name": "demo", "files": files})
	}))
	defer up.Close()
	reg, _, _ := newTestRegistry(t, registry.ModeProxy, up.URL, nil)
	rec := doRequest(t, reg, "GET", "/simple/demo/", map[string]string{"Accept": "application/vnd.pypi.simple.v1+json"})
	var index struct {
		Files []json.RawMessage `json:"files"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &index); err != nil {
		t.Fatal(err)
	}
	if rec.Code != 200 || len(index.Files) != len(files) {
		t.Fatalf("index: status %d, files %d, want %d", rec.Code, len(index.Files), len(files))
	}
}

func TestProxyMetadataIsVerifiedAndCached(t *testing.T) {
	for _, corrupt := range []bool{false, true} {
		t.Run(fmt.Sprint(corrupt), func(t *testing.T) {
			metadata := []byte("Metadata-Version: 2.1\nName: demo\nVersion: 1.0\n\n")
			sum := sha256.Sum256(metadata)
			digest := fmt.Sprintf("%x", sum)
			hits := 0
			up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				switch req.URL.Path {
				case "/simple/demo/":
					w.Header().Set("Content-Type", "application/vnd.pypi.simple.v1+json")
					_ = json.NewEncoder(w).Encode(map[string]any{"name": "demo", "files": []map[string]any{{
						"filename": "demo-1.0-py3-none-any.whl", "url": "http://" + req.Host + "/files/demo.whl#sha256=ignored",
						"core-metadata": map[string]string{"sha256": digest},
					}}})
				case "/files/demo.whl.metadata":
					hits++
					if corrupt {
						_, _ = w.Write([]byte("corrupted"))
					} else {
						_, _ = w.Write(metadata)
					}
				default:
					http.NotFound(w, req)
				}
			}))
			defer up.Close()
			reg, _, _ := newTestRegistry(t, registry.ModeProxy, up.URL, nil)
			rec := doRequest(t, reg, "GET", "/simple/demo/", map[string]string{"Accept": "application/vnd.pypi.simple.v1+json"})
			var index struct {
				Files []struct {
					Metadata map[string]string `json:"core-metadata"`
				} `json:"files"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &index); err != nil {
				t.Fatal(err)
			}
			if len(index.Files) != 1 || index.Files[0].Metadata["sha256"] != digest {
				t.Fatalf("invalid metadata advertisement: %s", rec.Body.String())
			}
			for i := 0; i < 2; i++ {
				rec = doRequest(t, reg, "GET", "/packages/demo/1.0/demo-1.0-py3-none-any.whl.metadata", nil)
				if corrupt {
					if rec.Code != 502 {
						t.Fatalf("expected corrupt metadata rejected, got %d", rec.Code)
					}
				} else if rec.Code != 200 || rec.Body.String() != string(metadata) {
					t.Fatalf("metadata: %d %s", rec.Code, rec.Body.String())
				}
			}
			if !corrupt && hits != 1 {
				t.Fatalf("metadata fetched %d times, want once", hits)
			}
		})
	}
}

func TestProxyPreservesMetadataVerifiesHashAndCachesOffline(t *testing.T) {
	for _, corrupt := range []bool{false, true} {
		t.Run(fmt.Sprint(corrupt), func(t *testing.T) {
			payload := buildWheel(t, "demo", "1.0", ">=3.8")
			digest := fmt.Sprintf("%x", sha256.Sum256(payload))
			var hits atomic.Int32
			var down atomic.Bool
			up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				if down.Load() {
					http.Error(w, "offline", 503)
					return
				}
				switch req.URL.Path {
				case "/custom/simple/demo/":
					w.Header().Set("Content-Type", "application/vnd.pypi.simple.v1+json")
					_ = json.NewEncoder(w).Encode(map[string]any{"name": "demo", "files": []map[string]any{{
						"filename": "demo-1.0-py3-none-any.whl", "url": "../../files/demo.whl",
						"hashes": map[string]string{"sha256": digest}, "requires-python": ">=3.8",
						"core-metadata": map[string]string{"sha256": strings.Repeat("a", 64)},
					}}})
				case "/custom/files/demo.whl":
					hits.Add(1)
					if corrupt {
						w.Write([]byte("corrupted"))
					} else {
						w.Write(payload)
					}
				default:
					http.NotFound(w, req)
				}
			}))
			defer up.Close()
			reg, _, _ := newTestRegistry(t, registry.ModeProxy, up.URL+"/custom/simple/", nil)
			rec := doRequest(t, reg, "GET", "/simple/demo/", nil)
			if rec.Code != 200 {
				t.Fatalf("index: %d %s", rec.Code, rec.Body.String())
			}
			for i := 0; i < 2; i++ {
				rec = doRequest(t, reg, "GET", "/packages/demo/1.0/demo-1.0-py3-none-any.whl", nil)
				if corrupt {
					if rec.Code != 502 {
						t.Fatalf("corrupt archive accepted: %d", rec.Code)
					}
					continue
				}
				if rec.Code != 200 || !bytes.Equal(rec.Body.Bytes(), payload) {
					t.Fatalf("file: %d %s", rec.Code, rec.Body.String())
				}
				if rec.Header().Get("Content-Length") != fmt.Sprint(len(payload)) {
					t.Fatal("missing download length")
				}
				down.Store(true)
			}
			if !corrupt {
				if hits.Load() != 1 {
					t.Fatalf("archive fetched %d times", hits.Load())
				}
				rec = doRequest(t, reg, "GET", "/simple/demo/", map[string]string{"Accept": "application/vnd.pypi.simple.v1+json"})
				var index struct {
					Files []struct {
						RequiresPython string            `json:"requires-python"`
						Metadata       map[string]string `json:"core-metadata"`
					} `json:"files"`
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &index); err != nil {
					t.Fatal(err)
				}
				if len(index.Files) != 1 || index.Files[0].RequiresPython != ">=3.8" || index.Files[0].Metadata["sha256"] != strings.Repeat("a", 64) {
					t.Fatalf("metadata lost after caching: %s", rec.Body.String())
				}
			}
		})
	}
}
