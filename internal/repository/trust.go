package repository

import (
	"bytes"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Доверенные открытые ключи берутся только из локальной конфигурации.
type publishers struct {
	Required bool              `json:"required"`
	Keys     map[string]string `json:"keys"`
}

var revisionPattern = regexp.MustCompile("^[0-9a-f]{40}$|^[0-9a-f]{64}$")

func trustedKey(url string) (ed25519.PublicKey, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(filepath.Join(dir, "doctor", "publishers.json"))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var policy publishers
	if !json.Valid(raw) {
		return nil, fmt.Errorf("publishers.json: некорректный JSON")
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(&policy); err != nil {
		return nil, fmt.Errorf("publishers.json: %w", err)
	}
	if policy.Keys == nil {
		return nil, fmt.Errorf("publishers.json: укажите объект keys")
	}
	value, ok := policy.Keys[url]
	if !ok && !policy.Required {
		return nil, nil
	}
	key, err := hex.DecodeString(value)
	if err != nil || len(key) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("для %s нет корректного ключа издателя", url)
	}
	return key, nil
}

func verifySignature(url string, data []byte, publisher, signature string) error {
	base, _, _ := strings.Cut(url, "#")
	key, err := trustedKey(base)
	if err != nil {
		return err
	}
	if len(key) == 0 && publisher == "" && signature == "" {
		return nil
	}
	if len(key) == 0 || publisher != hex.EncodeToString(key) {
		return fmt.Errorf("ключ издателя %s изменён или отозван", base)
	}
	sig, err := hex.DecodeString(signature)
	if err != nil || !ed25519.Verify(key, data, sig) {
		return fmt.Errorf("неверная подпись Ed25519 для %s", base)
	}
	return nil
}

func signatureFor(run func(...string) ([]byte, error), ref, name string, key ed25519.PublicKey, data []byte) (string, error) {
	if len(key) == 0 {
		return "", nil
	}
	object := ref + ":" + name + ".sig"
	size, err := run("-C", "repo", "cat-file", "-s", object)
	if err != nil || strings.TrimSpace(string(size)) != "64" {
		return "", fmt.Errorf("ожидалась подпись %s.sig длиной 64 байта", name)
	}
	sig, err := run("-C", "repo", "cat-file", "blob", object)
	if err != nil || !ed25519.Verify(key, data, sig) {
		return "", fmt.Errorf("неверная подпись Ed25519 для %s", name)
	}
	return hex.EncodeToString(sig), nil
}
