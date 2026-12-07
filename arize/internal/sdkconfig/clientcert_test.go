package sdkconfig_test

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"log"
	"math/big"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/Arize-ai/client-go-v2/arize/internal/sdkconfig"
)

func writeTestKeyPair(t *testing.T) (certPEM, keyPEM []byte) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "test-client"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}),
		pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER})
}

func writeFile(t *testing.T, path string, data []byte, mode os.FileMode) string {
	t.Helper()
	if err := os.WriteFile(path, data, mode); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadClientCertificate(t *testing.T) {
	dir := t.TempDir()
	certPEM, keyPEM := writeTestKeyPair(t)
	_, otherKeyPEM := writeTestKeyPair(t)

	certPath := writeFile(t, filepath.Join(dir, "client.crt"), certPEM, 0o644)
	keyPath := writeFile(t, filepath.Join(dir, "client.key"), keyPEM, 0o600)
	sharedKeyPath := writeFile(t, filepath.Join(dir, "shared.key"), keyPEM, 0o644)
	otherKeyPath := writeFile(t, filepath.Join(dir, "other.key"), otherKeyPEM, 0o600)
	notPEMPath := writeFile(t, filepath.Join(dir, "garbage.key"), []byte("not a key"), 0o600)
	encryptedPKCS8Path := writeFile(t, filepath.Join(dir, "enc-pkcs8.key"),
		pem.EncodeToMemory(&pem.Block{Type: "ENCRYPTED PRIVATE KEY", Bytes: []byte("opaque")}), 0o600)
	encryptedLegacyPath := writeFile(t, filepath.Join(dir, "enc-legacy.key"),
		pem.EncodeToMemory(&pem.Block{
			Type:    "EC PRIVATE KEY",
			Headers: map[string]string{"Proc-Type": "4,ENCRYPTED", "DEK-Info": "AES-256-CBC,00"},
			Bytes:   []byte("opaque"),
		}), 0o600)

	tests := []struct {
		name        string
		certPath    string
		keyPath     string
		wantErrText string
		wantWarning bool
	}{
		{name: "valid pair", certPath: certPath, keyPath: keyPath},
		{name: "key file accessible by others warns", certPath: certPath, keyPath: sharedKeyPath, wantWarning: runtime.GOOS != "windows"},
		{name: "missing cert file", certPath: filepath.Join(dir, "missing.crt"), keyPath: keyPath, wantErrText: "client_cert: reading"},
		{name: "missing key file", certPath: certPath, keyPath: filepath.Join(dir, "missing.key"), wantErrText: "client_key: reading"},
		{name: "key file without PEM", certPath: certPath, keyPath: notPEMPath, wantErrText: "client_key: no PEM data"},
		{name: "encrypted PKCS#8 key", certPath: certPath, keyPath: encryptedPKCS8Path, wantErrText: "encrypted private key"},
		{name: "encrypted legacy PEM key", certPath: certPath, keyPath: encryptedLegacyPath, wantErrText: "encrypted private key"},
		{name: "key does not match cert", certPath: certPath, keyPath: otherKeyPath, wantErrText: "client_cert/client_key"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			log.SetOutput(&logs)
			t.Cleanup(func() { log.SetOutput(os.Stderr) })

			cert, err := sdkconfig.LoadClientCertificate(tt.certPath, tt.keyPath)
			if tt.wantErrText != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErrText) {
					t.Fatalf("want error containing %q, got %v", tt.wantErrText, err)
				}
				if strings.Contains(err.Error(), "-----BEGIN") {
					t.Errorf("error leaked PEM content: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(cert.Certificate) != 1 {
				t.Errorf("want 1 certificate in chain, got %d", len(cert.Certificate))
			}
			gotWarning := strings.Contains(logs.String(), "accessible by group or others")
			if gotWarning != tt.wantWarning {
				t.Errorf("warning logged = %t, want %t (logs: %q)", gotWarning, tt.wantWarning, logs.String())
			}
		})
	}
}

func TestLoadClientCertificate_WarnsOncePerKeyPath(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("key file permissions are not checked on Windows")
	}
	dir := t.TempDir()
	certPEM, keyPEM := writeTestKeyPair(t)
	certPath := writeFile(t, filepath.Join(dir, "client.crt"), certPEM, 0o644)
	keyPath := writeFile(t, filepath.Join(dir, "shared.key"), keyPEM, 0o644)

	var logs bytes.Buffer
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	for range 3 {
		if _, err := sdkconfig.LoadClientCertificate(certPath, keyPath); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if got := strings.Count(logs.String(), "accessible by group or others"); got != 1 {
		t.Errorf("warning logged %d times, want 1 (logs: %q)", got, logs.String())
	}
}
