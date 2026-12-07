package arize_test

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Arize-ai/client-go-v2/arize"
	"github.com/Arize-ai/client-go-v2/arize/spaces"
)

func TestNewClient(t *testing.T) {
	tests := []struct {
		name    string
		cfg     arize.Config
		wantErr error
	}{
		{
			name:    "valid config",
			cfg:     arize.Config{APIKey: "test-key"},
			wantErr: nil,
		},
		{
			name:    "missing API key",
			cfg:     arize.Config{},
			wantErr: arize.ErrMissingAPIKey,
		},
		{
			name: "multiple endpoint overrides",
			cfg: arize.Config{
				APIKey:     "key",
				Region:     arize.RegionEUWest,
				SingleHost: "host.example.com",
			},
			wantErr: arize.ErrMultipleEndpointOverrides,
		},
		{
			name:    "client cert without client key",
			cfg:     arize.Config{APIKey: "key", ClientCert: "/certs/client.crt"},
			wantErr: arize.ErrIncompleteClientCert,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := arize.NewClient(tt.cfg)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("want error %v, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if client == nil {
				t.Fatal("expected non-nil client")
			}
		})
	}
}

func TestNewClient_TransportErrors(t *testing.T) {
	dir := t.TempDir()

	invalidPEM := filepath.Join(dir, "invalid.pem")
	if err := os.WriteFile(invalidPEM, []byte("not a certificate"), 0600); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name        string
		cfg         arize.Config
		wantErrText string
	}{
		{
			name:        "SSLCACert file does not exist",
			cfg:         arize.Config{APIKey: "key", SSLCACert: "/nonexistent/path/ca.pem"},
			wantErrText: "ssl_ca_cert",
		},
		{
			name:        "SSLCACert file contains no valid PEM",
			cfg:         arize.Config{APIKey: "key", SSLCACert: invalidPEM},
			wantErrText: "ssl_ca_cert",
		},
		{
			name:        "ProxyURL is not a valid URL",
			cfg:         arize.Config{APIKey: "key", ProxyURL: "://bad-url"},
			wantErrText: "proxy_url",
		},
		{
			name:        "ClientCert file does not exist",
			cfg:         arize.Config{APIKey: "key", ClientCert: "/nonexistent/client.crt", ClientKey: "/nonexistent/client.key"},
			wantErrText: "client_cert",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := arize.NewClient(tt.cfg)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if !strings.Contains(err.Error(), tt.wantErrText) {
				t.Errorf("want error containing %q, got %q", tt.wantErrText, err.Error())
			}
		})
	}
}

func TestClient_Config_ReturnsResolved(t *testing.T) {
	client, err := arize.NewClient(arize.Config{
		APIKey: "test-key",
		Region: arize.RegionEUWest,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	cfg := client.Config()
	if cfg.APIKey != "test-key" {
		t.Errorf("APIKey: want test-key, got %s", cfg.APIKey)
	}
	if cfg.APIHost != "api.eu-west-1a.arize.com" {
		t.Errorf("APIHost should reflect region resolution, got %s", cfg.APIHost)
	}
}

type testPKI struct {
	caPool   *x509.CertPool
	certPath string
	keyPath  string
}

func newTestPKI(t *testing.T, commonName string) testPKI {
	t.Helper()
	dir := t.TempDir()
	now := time.Now()

	caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	caTmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "test-ca"},
		NotBefore:             now.Add(-time.Hour),
		NotAfter:              now.Add(time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign,
	}
	caDER, err := x509.CreateCertificate(rand.Reader, caTmpl, caTmpl, &caKey.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	caCert, err := x509.ParseCertificate(caDER)
	if err != nil {
		t.Fatal(err)
	}

	clientKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	clientTmpl := &x509.Certificate{
		SerialNumber: big.NewInt(2),
		Subject:      pkix.Name{CommonName: commonName},
		NotBefore:    now.Add(-time.Hour),
		NotAfter:     now.Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}
	clientDER, err := x509.CreateCertificate(rand.Reader, clientTmpl, caCert, &clientKey.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(clientKey)
	if err != nil {
		t.Fatal(err)
	}

	certPath := filepath.Join(dir, "client.crt")
	keyPath := filepath.Join(dir, "client.key")
	if err := os.WriteFile(certPath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: clientDER}), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keyPath, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}), 0o600); err != nil {
		t.Fatal(err)
	}

	pool := x509.NewCertPool()
	pool.AddCert(caCert)
	return testPKI{caPool: pool, certPath: certPath, keyPath: keyPath}
}

func TestNewClient_PresentsClientCertificate(t *testing.T) {
	const clientCN = "arize-go-sdk-test-client"
	pki := newTestPKI(t, clientCN)

	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.TLS == nil || len(r.TLS.PeerCertificates) == 0 {
			t.Error("server received no client certificate")
		} else if got := r.TLS.PeerCertificates[0].Subject.CommonName; got != clientCN {
			t.Errorf("client certificate CN: want %q, got %q", clientCN, got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"spaces":[],"pagination":{"has_more":false}}`))
	}))
	srv.TLS = &tls.Config{ClientAuth: tls.RequireAndVerifyClientCert, ClientCAs: pki.caPool}
	srv.StartTLS()
	t.Cleanup(srv.Close)

	serverCAPath := filepath.Join(t.TempDir(), "server-ca.pem")
	if err := os.WriteFile(serverCAPath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw}), 0o600); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name       string
		clientCert string
		clientKey  string
		wantErr    bool
	}{
		{name: "with client certificate", clientCert: pki.certPath, clientKey: pki.keyPath},
		{name: "without client certificate", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("ARIZE_CLIENT_CERT", "")
			t.Setenv("ARIZE_CLIENT_KEY", "")
			client, err := arize.NewClient(arize.Config{
				APIKey:     "test-key",
				APIHost:    srv.Listener.Addr().String(),
				APIScheme:  "https",
				SSLCACert:  serverCAPath,
				ClientCert: tt.clientCert,
				ClientKey:  tt.clientKey,
			})
			if err != nil {
				t.Fatalf("NewClient: %v", err)
			}
			_, err = client.Spaces.List(context.Background(), spaces.ListRequest{})
			if tt.wantErr {
				if err == nil {
					t.Fatal("want TLS handshake error without a client certificate, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("Spaces.List: %v", err)
			}
		})
	}
}

func TestNewClient_PresentsClientCertificateWhenServerAdvertisesAnotherCA(t *testing.T) {
	const clientCN = "arize-go-sdk-test-client"
	pki := newTestPKI(t, clientCN)
	decoyCAs := newCAPool(t, "decoy-ca")

	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"spaces":[],"pagination":{"has_more":false}}`))
	}))
	srv.TLS = &tls.Config{
		ClientAuth: tls.RequireAnyClientCert,
		// The advertised acceptable-CA list names a CA that did not issue the
		// client certificate; trust is still checked against the real CA.
		ClientCAs: decoyCAs,
		VerifyPeerCertificate: func(rawCerts [][]byte, _ [][]*x509.Certificate) error {
			leaf, err := x509.ParseCertificate(rawCerts[0])
			if err != nil {
				return err
			}
			_, err = leaf.Verify(x509.VerifyOptions{
				Roots:     pki.caPool,
				KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
			})
			return err
		},
	}
	srv.StartTLS()
	t.Cleanup(srv.Close)

	serverCAPath := filepath.Join(t.TempDir(), "server-ca.pem")
	if err := os.WriteFile(serverCAPath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw}), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("ARIZE_CLIENT_CERT", "")
	t.Setenv("ARIZE_CLIENT_KEY", "")
	client, err := arize.NewClient(arize.Config{
		APIKey:     "test-key",
		APIHost:    srv.Listener.Addr().String(),
		APIScheme:  "https",
		SSLCACert:  serverCAPath,
		ClientCert: pki.certPath,
		ClientKey:  pki.keyPath,
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if _, err := client.Spaces.List(context.Background(), spaces.ListRequest{}); err != nil {
		t.Fatalf("Spaces.List: %v", err)
	}
}

func newCAPool(t *testing.T, commonName string) *x509.CertPool {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: commonName},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(cert)
	return pool
}
