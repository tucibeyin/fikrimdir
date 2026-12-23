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
	// O_EXCL: var olan dosyanın üzerine asla yazılmaz (denetim ile yazma arasında yarış da olmaz).
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return errors.New("cüzdan dosyası zaten var: " + path)
		}
		return err
	}
	if _, err := f.Write(b); err != nil {
		f.Close()
		os.Remove(path)
		return err
	}
	return f.Close()
}

// Load, dosyadan okuyup kurtarma ifadesini açar.
func Load(path, pass string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return Unseal(b, pass)
}
