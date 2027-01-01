package host

import (
	"crypto/ed25519"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

func TestCertificatesOnlyDates(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	cert := x509.Certificate{SerialNumber: big.NewInt(42), Subject: pkix.Name{CommonName: "secret.example"}, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(48 * time.Hour)}
	der, err := x509.CreateCertificate(nil, &cert, &cert, pub, priv)
	if err != nil {
		t.Fatal(err)
	}
	data := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	for file, raw := range map[string][]byte{"secret.crt": data, "private.key": []byte("secret"), "other.cer": der} {
		if err := os.WriteFile(filepath.Join(dir, file), raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(dir, "private.key"), filepath.Join(dir, "link.crt")); err != nil {
		t.Log(err)
	}
	v, err := certificateDates(dir, now)
	if err != nil || len(v) != 2 || v[0].Values["days"] != 2 {
		t.Fatal(v, err)
	}
	raw, _ := json.Marshal(v)
	if strings.Contains(string(raw), "secret") {
		t.Fatal(string(raw))
	}
	if certificateDate([]byte("private"), now, 1).State != "invalid" {
		t.Fatal("неверный формат")
	}
}

func TestSecuritySources(t *testing.T) {
	root := t.TempDir()
	if _, err := secureBoot(root); err == nil {
		t.Fatal("нет переменной UEFI")
	}
	if err := os.MkdirAll(filepath.Join(root, "efivars"), 0700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(root, "efivars", "SecureBoot-8be4df61-93ca-11d2-aa0d-00e098032b8c")
	if err := os.WriteFile(file, []byte{7, 0, 0, 0, 1}, 0600); err != nil {
		t.Fatal(err)
	}
	v, err := secureBoot(root)
	if err != nil || len(v) != 1 || v[0].State != "enabled" {
		t.Fatal(v, err)
	}
	if _, err = linuxSecurity(root); err == nil {
		t.Fatal("нет LSM")
	}
	if err := os.MkdirAll(filepath.Join(root, "kernel/security"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "kernel/security/lsm"), []byte("landlock,apparmor"), 0600); err != nil {
		t.Fatal(err)
	}
	v, err = linuxSecurity(root)
	if err != nil || v[1].State != "active" {
		t.Fatal(v, err)
	}
	if _, err = cryptLayers([]byte("{}")); err == nil {
		t.Fatal("нет корневого тома")
	}
	raw := `{"blockdevices":[{"type":"crypt","children":[{"type":"lvm","mountpoints":["/","/secret"]}]},{"type":"part","mountpoints":["/boot"]}]}`
	v, err = cryptLayers([]byte(raw))
	if err != nil || len(v) != 2 || v[0].State != "crypt" || v[1].State != "no-crypt-layer" {
		t.Fatal(v, err)
	}
	v, err = parseServices("Id=nftables.service\nLoadState=loaded\nActiveState=active", []string{"nftables.service"})
	if err != nil || len(v) != 1 || v[0].State != "active" {
		t.Fatal(v, err)
	}
	if err = ValidateSource(p.Manifest{}, "security.audit"); err == nil {
		t.Fatal("разрешён сетевой источник без флага")
	}
}

func TestBackupAge(t *testing.T) {
	now := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	v, err := backupAge([]byte(`{"enabled":true,"last_success":"2026-12-30T00:00:00Z"}`), now)
	if err != nil || v[0].Values["hours"] != 48 || v[0].Values["max_age_hours"] != 168 {
		t.Fatal(err, v)
	}
	for _, bad := range []string{"{}", `{"enabled":true,"max_age_hours":-1}`, `{"enabled":true,"last_success":"2027-01-02T00:00:00Z"}`} {
		if _, err = backupAge([]byte(bad), now); err == nil {
			t.Fatal(bad)
		}
	}
}

func TestServiceAge(t *testing.T) {
	now := time.Date(2027, 1, 1, 1, 0, 0, 0, time.UTC)
	props := propertiesMap("Result=success\nExecMainStatus=0\nExecMainExitTimestamp=Fri 2027-01-01 00:00:00 UTC")
	if v := serviceAge(props, now); v["hours"] != 1 {
		t.Fatal(v)
	}
	props["Result"] = "failed"
	if serviceAge(props, now) != nil {
		t.Fatal("ошибка службы засчитана как успех")
	}
}
