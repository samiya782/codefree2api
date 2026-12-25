package lines

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstalledPluginVersionPicksHighest(t *testing.T) {
	root := t.TempDir()
	writePluginVersion(t, root, "3.2.0")
	writePluginVersion(t, root, "3.10.0")
	writePluginVersion(t, root, "3.4.1")
	if got := installedPluginVersion([]string{root}); got != "3.10.0" {
		t.Fatalf("got %q", got)
	}
}

func TestPluginUsesInstalledVersion(t *testing.T) {
	root := t.TempDir()
	writePluginVersion(t, root, "3.4.1")
	var raw []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		switch r.URL.Path {
		case "/api/acbackend/usermanager/v1/users/project":
			if jsonString(t, body, "version") != "3.4.1" {
				t.Fatal("project version")
			}
			_, _ = io.WriteString(w, `{"project":{"id":12,"name":"Demo"}}`)
		case recordPath:
			raw = append([]byte(nil), body...)
			_, _ = io.WriteString(w, `{"optResult":0}`)
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer srv.Close()
	opt, out := pluginOpt(t, srv)
	opt.ExtensionDirs = []string{root}
	err := Run(context.Background(), []string{"plugin", "--remote", "https://example.test/repo", "--editor-version", "1.99.0", "8", "3"}, opt)
	if err != nil || out.Len() == 0 {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"pluginVersion":"3.4.1"`) {
		t.Fatalf("body %s", raw)
	}
}

func writePluginVersion(t *testing.T, root, version string) {
	t.Helper()
	dir := filepath.Join(root, pluginExtensionPrefix+version)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"version":"`+version+`"}`), 0o644); err != nil {
		t.Fatal(err)
	}
}
