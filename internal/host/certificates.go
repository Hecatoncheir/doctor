package host

import (
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Hecatoncheir/doctor/internal/facts"
)

// Читаем только специально добавленные публичные сертификаты. Не открываем символьные ссылки и хранилища ключей.
func certificateDates(dir string, now time.Time) ([]facts.Device, error) {
	result := []facts.Device{}
	root, err := os.OpenRoot(dir)
	if os.IsNotExist(err) {
		return result, nil
	}
	if err != nil {
		return nil, fmt.Errorf("каталог сертификатов недоступен")
	}
	defer root.Close()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("не удалось прочитать список сертификатов")
	}
	for _, entry := range entries {
		ext := strings.ToLower(filepath.Ext(entry.Name()))
		if !entry.Type().IsRegular() || ext != ".crt" && ext != ".cer" {
			continue
		}
		info, err := entry.Info()
		if err != nil || info.Size() > 1<<20 || len(result) >= 200 {
			return nil, fmt.Errorf("превышено ограничение чтения сертификатов")
		}
		raw, err := root.ReadFile(entry.Name())
		if err != nil {
			return nil, fmt.Errorf("не удалось прочитать открытый сертификат")
		}
		result = append(result, certificateDate(raw, now, len(result)+1))
	}
	return result, nil
}

func certificateDate(data []byte, now time.Time, index int) facts.Device {
	v := facts.Device{Name: fmt.Sprintf("X.509 №%d", index), State: "invalid"}
	if block, rest := pem.Decode(data); block != nil {
		if block.Type != "CERTIFICATE" || len(strings.TrimSpace(string(rest))) != 0 {
			return v
		}
		data = block.Bytes
	}
	cert, err := x509.ParseCertificate(data)
	if err != nil {
		return v
	}
	v.State = cert.NotAfter.UTC().Format(time.RFC3339)
	v.Values = map[string]float64{"days": math.Floor(cert.NotAfter.Sub(now).Hours() / 24)}
	if now.Before(cert.NotBefore) {
		v.Values["pending"] = 1
	}
	return v
}
