//go:build !js

package wallet

import (
	"errors"
	"os"
	"path/filepath"
)

// Save, Seal çıktısını dosyaya yazar (mevcut dosyanın üzerine yazmaz).
func Save(path, mnemonic, pass string) error {
	b, err := Seal(mnemonic, pass)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	if _, err := os.Stat(path); err == nil {
		return errors.New("cüzdan dosyası zaten var: " + path)
	}
	return os.WriteFile(path, b, 0o600)
}

// Load, dosyadan okuyup kurtarma ifadesini açar.
func Load(path, pass string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return Unseal(b, pass)
}
