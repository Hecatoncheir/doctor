package selfupdate

import (
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type fakeTransport func(*http.Request) (*http.Response, error)

func (f fakeTransport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestDownload(t *testing.T) {
	old := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = old })
	name := assetName("doctor-minimal")
	body := "test binary"
	url := downloads + "v1.1.0/" + name
	http.DefaultTransport = fakeTransport(func(req *http.Request) (*http.Response, error) {
		data := body
		switch req.URL.String() {
		case latest:
			data = fmt.Sprintf(`{"tag_name":"v1.1.0","assets":[{"name":%q,"browser_download_url":%q,"digest":"sha256:%x"}]}`, name, url, sha256.Sum256([]byte(body)))
		case url:
		default:
			return nil, fmt.Errorf("неожиданный URL %s", req.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(data))}, nil
	})
	tag, asset, err := Check(t.Context(), "v1.0.0", "doctor-minimal")
	if err != nil || tag != "v1.1.0" {
		t.Fatal(tag, err)
	}
	path := filepath.Join(t.TempDir(), "doctor-minimal")
	if err = os.WriteFile(path, []byte("original"), 0755); err != nil {
		t.Fatal(err)
	}
	if err = asset.Apply(t.Context(), path); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != body {
		t.Fatal(err)
	}
}
