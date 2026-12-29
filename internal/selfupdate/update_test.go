package selfupdate

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRelease(t *testing.T) {
	digest := fmt.Sprintf("sha256:%x", sha256.Sum256([]byte("next")))
	name := assetName("doctor")
	r := Release{Tag: "v1.2.0", Assets: []Asset{{name, digest, downloads + "v1.2.0/" + name}}}
	a, err := r.choose("v1.1.9", "doctor")
	if err != nil || a.Name != name {
		t.Fatal(a, err)
	}
	if a, err := r.choose("v2.0.0", "doctor"); err != nil || a.Name != "" {
		t.Fatal(a, err)
	}
	if _, err := r.choose("dev", "doctor-minimal"); err == nil {
		t.Fatal("не учтён вариант сборки")
	}
	r.Assets[0].Digest = ""
	if _, err := r.choose("dev", "doctor"); err == nil {
		t.Fatal("не проверена сумма")
	}
	path := filepath.Join(t.TempDir(), "doctor")
	if err := os.WriteFile(path, []byte("old"), 0755); err != nil {
		t.Fatal(err)
	}
	if replace(path, strings.NewReader("bad"), digest) == nil {
		t.Fatal("подмена файла")
	}
	if err := replace(path, strings.NewReader("next"), digest); err != nil {
		t.Fatal(err)
	}
	for f, v := range map[string]string{path: "next", path + ".previous": "old"} {
		if b, err := os.ReadFile(f); err != nil || string(b) != v {
			t.Fatal(string(b), err)
		}
	}
}
