//go:build minimal

package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"os"
	"testing"
)

type checkTransport func(*http.Request) (*http.Response, error)

func (f checkTransport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestMinimalDownload(t *testing.T) {
	old, tag, hash := http.DefaultTransport, version, officialDigest
	defer func() { http.DefaultTransport, version, officialDigest = old, tag, hash }()
	image, err := os.ReadFile("builtin/official.wasm")
	if err != nil {
		t.Fatal(err)
	}
	version = "v1.0.0"
	officialDigest = fmt.Sprintf("%x", sha256.Sum256(image))
	payload := image
	calls := 0
	http.DefaultTransport = checkTransport(func(req *http.Request) (*http.Response, error) {
		calls++
		if req.URL.String() != "https://github.com/Hecatoncheir/doctor/releases/download/v1.0.0/official.wasm" {
			return nil, fmt.Errorf("неверный URL %s", req.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(payload))}, nil
	})
	a := newTestApp(t)
	a.ReloadStyle()
	t.Setenv("DOCTOR_CHECKS", a.Directory)
	scan(t.Context(), a)
	if len(a.Entries) != 0 || calls != 0 {
		t.Fatal("неожиданная загрузка")
	}
	if _, err := officialPlan(a, []string{"missing-profile"}); err == nil {
		t.Fatal("неизвестный профиль")
	}
	plan, err := prepare(t.Context(), a, request{Action: "install", Target: "official", Names: []string{"storage"}})
	if err != nil || calls != 0 {
		t.Fatal(err)
	}
	if err = plan.Apply(t.Context()); err != nil {
		t.Fatal(err)
	}
	scan(t.Context(), a)
	if len(a.Entries) == 0 || len(a.Errors) != 0 || len(a.Settings.Profiles) != 1 || a.Settings.Profiles[0] != "storage" {
		t.Fatal(a.Errors, a.Settings)
	}
	payload = []byte("tampered")
	if err = plan.Apply(t.Context()); err == nil {
		t.Fatal("заменён доверенный образ")
	}
	if data, err := officialBundle(a).Read(); err != nil || !bytes.Equal(data, image) {
		t.Fatal(err)
	}
	if err = os.WriteFile(officialBundle(a).Path, payload, 0600); err != nil {
		t.Fatal(err)
	}
	scan(t.Context(), a)
	if len(a.Entries) != 0 || len(a.Errors) != 1 {
		t.Fatal("принята подмена на диске")
	}
}
