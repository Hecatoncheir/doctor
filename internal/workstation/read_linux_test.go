package workstation

import (
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func TestLocalAPI(t *testing.T) {
	path := filepath.Join(t.TempDir(), "runtime.sock")
	listener, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/redirect" {
			http.Redirect(w, r, "http://example.invalid", 302)
			return
		}
		_, _ = w.Write([]byte(`{"models":[{"size_vram":42,"other":"not needed"}]}`))
	}))
	srv.Listener.Close()
	srv.Listener = listener
	srv.Start()
	defer srv.Close()
	var reply struct {
		Models []struct {
			Size int `json:"size_vram"`
		}
	}
	if err = getJSON(t.Context(), localSocket(path), "http://localhost/api/ps", &reply); err != nil || len(reply.Models) != 1 || reply.Models[0].Size != 42 {
		t.Fatal(reply, err)
	}
	if getJSON(t.Context(), localSocket(path), "http://localhost/redirect", &reply) == nil {
		t.Fatal("неожиданное перенаправление")
	}
}

func TestUnknownSource(t *testing.T) {
	if _, err := Read(t.Context(), "run.shell"); err == nil {
		t.Fatal("произвольная команда")
	}
}
