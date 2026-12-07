package sdkconfig

import (
	"crypto/tls"
	"encoding/pem"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"runtime"
	"strings"
	"sync"
)

const pemMarker = "-----BEGIN"

func containsPEM(s string) bool {
	return strings.Contains(s, pemMarker)
}

// LoadClientCertificate reads the PEM certificate and unencrypted PEM private
// key at the given paths and returns them as a tls.Certificate. It logs a
// warning when the key file is accessible by group or others. Errors name the
// file paths but never include file contents.
func LoadClientCertificate(certPath, keyPath string) (tls.Certificate, error) {
	certPEM, err := readPEMFile("client_cert", certPath)
	if err != nil {
		return tls.Certificate{}, err
	}
	keyPEM, err := readPEMFile("client_key", keyPath)
	if err != nil {
		return tls.Certificate{}, err
	}
	if isEncryptedKey(keyPEM) {
		return tls.Certificate{}, fmt.Errorf("client_key: %q is an encrypted private key; only unencrypted keys are supported", keyPath)
	}
	warnIfKeyFileShared(keyPath)

	cert, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		return tls.Certificate{}, fmt.Errorf("client_cert/client_key: loading %q and %q: %w", certPath, keyPath, err)
	}
	return cert, nil
}

func readPEMFile(field, path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		var pathErr *fs.PathError
		if errors.As(err, &pathErr) {
			err = pathErr.Err
		}
		return nil, fmt.Errorf("%s: reading %q: %w", field, path, err)
	}
	if !strings.Contains(string(data), pemMarker) {
		return nil, fmt.Errorf("%s: no PEM data found in %q", field, path)
	}
	return data, nil
}

func isEncryptedKey(keyPEM []byte) bool {
	rest := keyPEM
	for {
		var block *pem.Block
		block, rest = pem.Decode(rest)
		if block == nil {
			return false
		}
		if block.Type == "ENCRYPTED PRIVATE KEY" || strings.Contains(block.Headers["Proc-Type"], "ENCRYPTED") {
			return true
		}
	}
}

// sharedKeyWarned holds the key paths already warned about, so building
// several clients from one config logs the warning once per process.
var sharedKeyWarned sync.Map

func warnIfKeyFileShared(keyPath string) {
	if runtime.GOOS == "windows" {
		return
	}
	info, err := os.Stat(keyPath)
	if err != nil {
		return
	}
	if info.Mode().Perm()&0o077 == 0 {
		return
	}
	if _, warned := sharedKeyWarned.LoadOrStore(keyPath, struct{}{}); !warned {
		log.Printf("client_key file %q is accessible by group or others (mode %04o); restrict it with chmod 600", keyPath, info.Mode().Perm())
	}
}
