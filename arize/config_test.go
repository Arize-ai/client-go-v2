package arize_test

import (
	"errors"
	"fmt"
	"runtime"
	"strings"
	"testing"

	"github.com/Arize-ai/client-go-v2/arize"
)

func mustResolve(t *testing.T, cfg arize.Config) arize.Config {
	t.Helper()
	resolved, err := cfg.Resolve()
	if err != nil {
		t.Fatalf("Resolve returned error: %v", err)
	}
	return resolved
}

// A. TestConfig_Validate merges 7 Validate_* tests.
func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name            string
		cfg             arize.Config
		wantErrIs       error
		wantErrContains []string
	}{
		{
			name:      "missing API key",
			cfg:       arize.Config{},
			wantErrIs: arize.ErrMissingAPIKey,
		},
		{
			name:      "region + single host",
			cfg:       arize.Config{APIKey: "key", Region: arize.RegionEUWest, SingleHost: "custom.host.example.com"},
			wantErrIs: arize.ErrMultipleEndpointOverrides,
		},
		{
			name:            "invalid single port",
			cfg:             arize.Config{APIKey: "key", SingleHost: "host.example.com", SinglePort: 99999},
			wantErrContains: []string{"port"},
		},
		{
			name:      "single port alone triggers override",
			cfg:       arize.Config{APIKey: "key", Region: arize.RegionEUWest, SinglePort: 8443},
			wantErrIs: arize.ErrMultipleEndpointOverrides,
		},
		{
			name:            "max HTTP payload size below 1",
			cfg:             arize.Config{APIKey: "k", MaxHTTPPayloadSizeMB: 0.5},
			wantErrContains: []string{"max_http_payload_size_mb"},
		},
		{
			name:            "max past years below 1",
			cfg:             arize.Config{APIKey: "k", MaxPastYears: -1},
			wantErrContains: []string{"max_past_years"},
		},
		{
			name:            "multiple overrides lists all conflicting fields",
			cfg:             arize.Config{APIKey: "k", Region: arize.RegionEUWest, SingleHost: "host.example.com", BaseDomain: "example.com"},
			wantErrIs:       arize.ErrMultipleEndpointOverrides,
			wantErrContains: []string{"Region=", "SingleHost=", "BaseDomain="},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := mustResolve(t, tt.cfg)
			err := cfg.Validate()
			if tt.wantErrIs != nil {
				if !errors.Is(err, tt.wantErrIs) {
					t.Errorf("errors.Is(%v): want %v, got %v", tt.wantErrIs, tt.wantErrIs, err)
					return
				}
			}
			if len(tt.wantErrContains) > 0 {
				if err == nil {
					t.Errorf("expected non-nil error containing %v, got nil", tt.wantErrContains)
					return
				}
				for _, sub := range tt.wantErrContains {
					if !strings.Contains(err.Error(), sub) {
						t.Errorf("error %q should contain %q", err.Error(), sub)
					}
				}
			}
		})
	}
}

// B. TestConfig_Resolve_InvalidEnv merges 4 Invalid*Env tests.
func TestConfig_Resolve_InvalidEnv(t *testing.T) {
	tests := []struct {
		name   string
		envVar string
		value  string
	}{
		{"ARIZE_SINGLE_PORT invalid", "ARIZE_SINGLE_PORT", "not-a-number"},
		{"ARIZE_FLIGHT_PORT invalid", "ARIZE_FLIGHT_PORT", "abc"},
		{"ARIZE_MAX_HTTP_PAYLOAD_SIZE_MB invalid", "ARIZE_MAX_HTTP_PAYLOAD_SIZE_MB", "not-a-float"},
		{"ARIZE_MAX_PAST_YEARS invalid", "ARIZE_MAX_PAST_YEARS", "five"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(tt.envVar, tt.value)
			_, err := arize.Config{APIKey: "k"}.Resolve()
			if err == nil {
				t.Fatalf("expected error for malformed %s", tt.envVar)
			}
			if !strings.Contains(err.Error(), tt.envVar) {
				t.Errorf("error should mention env var name %q, got: %v", tt.envVar, err)
			}
		})
	}
}

// C. TestConfig_String_Masking merges 3 String_* tests.
func TestConfig_String_Masking(t *testing.T) {
	tests := []struct {
		name           string
		apiKey         string
		format         string
		wantContains   string
		wantNotContain string
	}{
		{"%v masks API key", "sk-test-deadbeef", "%v", "sk-tes***", "sk-test-deadbeef"},
		{"%+v also masks", "sk-test-deadbeef", "%+v", "", "sk-test-deadbeef"},
		{"empty API key not masked", "", "%v", "", "***"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := fmt.Sprintf(tt.format, arize.Config{APIKey: tt.apiKey})
			if tt.wantContains != "" && !strings.Contains(out, tt.wantContains) {
				t.Errorf("output should contain %q, got: %s", tt.wantContains, out)
			}
			if strings.Contains(out, tt.wantNotContain) {
				t.Errorf("output should NOT contain %q, got: %s", tt.wantNotContain, out)
			}
		})
	}
}

// D. TestConfig_Resolve_Precedence merges EnvVarOverride + ExplicitArgWinsOverEnv.
func TestConfig_Resolve_Precedence(t *testing.T) {
	tests := []struct {
		name     string
		env      map[string]string
		explicit arize.Config
		wantKey  string
		wantHost string
	}{
		{
			name:     "env vars override zero-value config",
			env:      map[string]string{"ARIZE_API_KEY": "env-key", "ARIZE_API_HOST": "custom.arize.com"},
			explicit: arize.Config{},
			wantKey:  "env-key",
			wantHost: "custom.arize.com",
		},
		{
			name:     "explicit arg wins over env",
			env:      map[string]string{"ARIZE_API_KEY": "env-key"},
			explicit: arize.Config{APIKey: "explicit-key"},
			wantKey:  "explicit-key",
			wantHost: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for k, v := range tt.env {
				t.Setenv(k, v)
			}
			cfg := mustResolve(t, tt.explicit)
			if cfg.APIKey != tt.wantKey {
				t.Errorf("APIKey: want %q, got %q", tt.wantKey, cfg.APIKey)
			}
			if tt.wantHost != "" && cfg.APIHost != tt.wantHost {
				t.Errorf("APIHost: want %q, got %q", tt.wantHost, cfg.APIHost)
			}
		})
	}
}

// E. TestConfig_Headers merges 2 Headers_* tests.
func TestConfig_Headers(t *testing.T) {
	tests := []struct {
		name         string
		cfg          arize.Config
		key          string
		want         string // exact value; empty means "must be non-empty"
		mustNotExist string // if non-empty: assert this key does NOT exist
	}{
		{"authorization is Bearer-prefixed key", arize.Config{APIKey: "my-key"}, "authorization", "Bearer my-key", ""},
		{"no canonical Authorization key", arize.Config{APIKey: "my-key"}, "", "", "Authorization"},
		{"sdk-language", arize.Config{APIKey: "k"}, "sdk-language", "go", ""},
		{"language-version", arize.Config{APIKey: "k"}, "language-version", runtime.Version(), ""},
		{"sdk-package-name", arize.Config{APIKey: "k"}, "sdk-package-name", "arize", ""},
		{"sdk-version non-empty", arize.Config{APIKey: "k"}, "sdk-version", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			headers := tt.cfg.Headers()
			if tt.mustNotExist != "" {
				if _, exists := headers[tt.mustNotExist]; exists {
					t.Errorf("header %q should not exist in headers map", tt.mustNotExist)
				}
			}
			if tt.key != "" {
				if tt.want != "" {
					if got := headers[tt.key]; got != tt.want {
						t.Errorf("header %q: want %q, got %q", tt.key, tt.want, got)
					}
				} else {
					if headers[tt.key] == "" {
						t.Errorf("header %q must be non-empty", tt.key)
					}
				}
			}
		})
	}
}

// F. TestConfig_Resolve_RequestVerifyEnv merges TruthyValues + FalsyValues + Unset.
func TestConfig_Resolve_RequestVerifyEnv(t *testing.T) {
	tests := []struct {
		name                   string
		envValue               string
		envUnset               bool
		wantInsecureSkipVerify bool
	}{
		{"1 → verify=true", "1", false, false},
		{"true → verify=true", "true", false, false},
		{"TRUE → verify=true", "TRUE", false, false},
		{"True → verify=true", "True", false, false},
		{"yes → verify=true", "yes", false, false},
		{"YES → verify=true", "YES", false, false},
		{"on → verify=true", "on", false, false},
		{"ON → verify=true", "ON", false, false},
		{"0 → verify=false", "0", false, true},
		{"false → verify=false", "false", false, true},
		{"FALSE → verify=false", "FALSE", false, true},
		{"False → verify=false", "False", false, true},
		{"no → verify=false", "no", false, true},
		{"NO → verify=false", "NO", false, true},
		{"off → verify=false", "off", false, true},
		{"random → verify=false", "random", false, true},
		{"unset → default false", "", true, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !tt.envUnset {
				t.Setenv("ARIZE_REQUEST_VERIFY", tt.envValue)
			}
			cfg := mustResolve(t, arize.Config{APIKey: "k"})
			if cfg.InsecureSkipVerify != tt.wantInsecureSkipVerify {
				t.Errorf("InsecureSkipVerify: want %v, got %v", tt.wantInsecureSkipVerify, cfg.InsecureSkipVerify)
			}
		})
	}
}

// G. TestConfig_Resolve_Hosts merges DefaultsApplied, Resolve_BaseDomain,
// Resolve_SingleHost, Resolve_SinglePort, Resolve_FlightDefaults,
// and the 4 Resolve_Region subtests.
func TestConfig_Resolve_Hosts(t *testing.T) {
	tests := []struct {
		name             string
		cfg              arize.Config
		wantAPIHost      string
		wantOTLPHost     string
		wantFlightHost   string
		wantFlightPort   int
		wantAPIPort      int
		wantOTLPPort     int
		wantFlightScheme string
		wantAPIURL       string
		wantAPIScheme    string
		wantISV          bool
		checkISV         bool
	}{
		{
			name:             "defaults",
			cfg:              arize.Config{APIKey: "k"},
			wantAPIHost:      "api.arize.com",
			wantOTLPHost:     "otlp.arize.com",
			wantFlightHost:   "flight.arize.com",
			wantFlightPort:   443,
			wantFlightScheme: "grpc+tls",
			wantAPIScheme:    "https",
			checkISV:         true,
			wantISV:          false,
		},
		{
			name:             "BaseDomain",
			cfg:              arize.Config{APIKey: "key", BaseDomain: "example.com"},
			wantAPIHost:      "api.example.com",
			wantOTLPHost:     "otlp.example.com",
			wantFlightHost:   "flight.example.com",
			wantFlightPort:   443,
			wantFlightScheme: "grpc+tls",
			wantAPIURL:       "https://api.example.com",
		},
		{
			name:           "SingleHost",
			cfg:            arize.Config{APIKey: "key", SingleHost: "single.host.example.com"},
			wantAPIHost:    "single.host.example.com",
			wantOTLPHost:   "single.host.example.com",
			wantFlightHost: "single.host.example.com",
			wantAPIURL:     "https://single.host.example.com",
		},
		{
			name:           "SinglePort overrides all ports",
			cfg:            arize.Config{APIKey: "key", SingleHost: "single.host.example.com", SinglePort: 8443},
			wantAPIHost:    "single.host.example.com",
			wantOTLPHost:   "single.host.example.com",
			wantFlightPort: 8443,
			wantAPIPort:    8443,
			wantOTLPPort:   8443,
			wantAPIURL:     "https://single.host.example.com:8443",
		},
		{
			name:         "SinglePort with http scheme produces correct APIURL",
			cfg:          arize.Config{APIKey: "key", SingleHost: "localhost", SinglePort: 4040, APIScheme: "http", OTLPScheme: "http"},
			wantAPIHost:  "localhost",
			wantAPIPort:  4040,
			wantOTLPPort: 4040,
			wantAPIURL:   "http://localhost:4040",
		},
		{
			name:        "APIPort alone without SinglePort",
			cfg:         arize.Config{APIKey: "key", APIPort: 8080},
			wantAPIHost: "api.arize.com",
			wantAPIPort: 8080,
			wantAPIURL:  "https://api.arize.com:8080",
		},
		{
			name:           "Region us-central",
			cfg:            arize.Config{APIKey: "key", Region: arize.RegionUSCentral},
			wantAPIHost:    "api.us-central-1a.arize.com",
			wantOTLPHost:   "otlp.us-central-1a.arize.com",
			wantFlightHost: "flight.us-central-1a.arize.com",
			wantFlightPort: 443,
		},
		{
			name:           "Region eu-west",
			cfg:            arize.Config{APIKey: "key", Region: arize.RegionEUWest},
			wantAPIHost:    "api.eu-west-1a.arize.com",
			wantOTLPHost:   "otlp.eu-west-1a.arize.com",
			wantFlightHost: "flight.eu-west-1a.arize.com",
			wantFlightPort: 443,
		},
		{
			name:           "Region ca-central",
			cfg:            arize.Config{APIKey: "key", Region: arize.RegionCACentral},
			wantAPIHost:    "api.ca-central-1a.arize.com",
			wantOTLPHost:   "otlp.ca-central-1a.arize.com",
			wantFlightHost: "flight.ca-central-1a.arize.com",
			wantFlightPort: 443,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := mustResolve(t, tt.cfg)
			if tt.wantAPIHost != "" && cfg.APIHost != tt.wantAPIHost {
				t.Errorf("APIHost: want %q, got %q", tt.wantAPIHost, cfg.APIHost)
			}
			if tt.wantOTLPHost != "" && cfg.OTLPHost != tt.wantOTLPHost {
				t.Errorf("OTLPHost: want %q, got %q", tt.wantOTLPHost, cfg.OTLPHost)
			}
			if tt.wantFlightHost != "" && cfg.FlightHost != tt.wantFlightHost {
				t.Errorf("FlightHost: want %q, got %q", tt.wantFlightHost, cfg.FlightHost)
			}
			if tt.wantFlightPort != 0 && cfg.FlightPort != tt.wantFlightPort {
				t.Errorf("FlightPort: want %d, got %d", tt.wantFlightPort, cfg.FlightPort)
			}
			if tt.wantAPIPort != 0 && cfg.APIPort != tt.wantAPIPort {
				t.Errorf("APIPort: want %d, got %d", tt.wantAPIPort, cfg.APIPort)
			}
			if tt.wantOTLPPort != 0 && cfg.OTLPPort != tt.wantOTLPPort {
				t.Errorf("OTLPPort: want %d, got %d", tt.wantOTLPPort, cfg.OTLPPort)
			}
			if tt.wantFlightScheme != "" && cfg.FlightScheme != tt.wantFlightScheme {
				t.Errorf("FlightScheme: want %q, got %q", tt.wantFlightScheme, cfg.FlightScheme)
			}
			if tt.wantAPIURL != "" && cfg.APIURL() != tt.wantAPIURL {
				t.Errorf("APIURL: want %q, got %q", tt.wantAPIURL, cfg.APIURL())
			}
			if tt.wantAPIScheme != "" && cfg.APIScheme != tt.wantAPIScheme {
				t.Errorf("APIScheme: want %q, got %q", tt.wantAPIScheme, cfg.APIScheme)
			}
			if tt.checkISV && cfg.InsecureSkipVerify != tt.wantISV {
				t.Errorf("InsecureSkipVerify: want %v, got %v", tt.wantISV, cfg.InsecureSkipVerify)
			}
		})
	}
}

// H. TestConfig_Resolve_DefaultsForNewFields converts 4 sequential checks into a table.
func TestConfig_Resolve_DefaultsForNewFields(t *testing.T) {
	cfg := mustResolve(t, arize.Config{APIKey: "k"})
	tests := []struct {
		name string
		got  any
		want any
	}{
		{"MaxHTTPPayloadSizeMB", cfg.MaxHTTPPayloadSizeMB, float64(8)},
		{"ArizeDirectory", cfg.ArizeDirectory, "~/.arize"},
		{"DisableCaching default false", cfg.DisableCaching, false},
		{"MaxPastYears", cfg.MaxPastYears, 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("want %v, got %v", tt.want, tt.got)
			}
		})
	}
}

// I. TestConfig_Resolve_EnvOverridesForNewFields converts 4 env-override checks into a table.
func TestConfig_Resolve_EnvOverridesForNewFields(t *testing.T) {
	t.Setenv("ARIZE_MAX_HTTP_PAYLOAD_SIZE_MB", "32.5")
	t.Setenv("ARIZE_DIRECTORY", "/var/arize")
	t.Setenv("ARIZE_ENABLE_CACHING", "false")
	t.Setenv("ARIZE_MAX_PAST_YEARS", "10")
	cfg := mustResolve(t, arize.Config{APIKey: "k"})
	tests := []struct {
		name string
		got  any
		want any
	}{
		{"MaxHTTPPayloadSizeMB from env", cfg.MaxHTTPPayloadSizeMB, 32.5},
		{"ArizeDirectory from env", cfg.ArizeDirectory, "/var/arize"},
		{"DisableCaching=true when ENABLE_CACHING=false", cfg.DisableCaching, true},
		{"MaxPastYears from env", cfg.MaxPastYears, 10},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("want %v, got %v", tt.want, tt.got)
			}
		})
	}
}

// J. TestConfig_APIURL covers no-port (default) and with-port cases.
func TestConfig_APIURL(t *testing.T) {
	tests := []struct {
		name    string
		cfg     arize.Config
		wantURL string
	}{
		{
			name:    "no port — scheme default applies",
			cfg:     arize.Config{APIKey: "key", APIHost: "api.arize.com", APIScheme: "https"},
			wantURL: "https://api.arize.com",
		},
		{
			name:    "with APIPort — port included in URL",
			cfg:     arize.Config{APIKey: "key", APIHost: "localhost", APIScheme: "http", APIPort: 4040},
			wantURL: "http://localhost:4040",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if url := tt.cfg.APIURL(); url != tt.wantURL {
				t.Errorf("APIURL: want %q, got %q", tt.wantURL, url)
			}
		})
	}
}

// K. TestConfig_Resolve_APIPortEnv checks ARIZE_API_PORT env var is picked up.
func TestConfig_Resolve_APIPortEnv(t *testing.T) {
	t.Setenv("ARIZE_API_PORT", "8080")
	cfg := mustResolve(t, arize.Config{APIKey: "key"})
	if cfg.APIPort != 8080 {
		t.Errorf("APIPort: want 8080, got %d", cfg.APIPort)
	}
	if url := cfg.APIURL(); url != "https://api.arize.com:8080" {
		t.Errorf("APIURL: want %q, got %q", "https://api.arize.com:8080", url)
	}
}

func TestConfig_SSLCACert(t *testing.T) {
	tests := []struct {
		name        string
		cfg         arize.Config
		envVars     map[string]string
		wantCACert  string
		wantErrIs   error
		wantErrText string
	}{
		{
			name:       "default empty",
			cfg:        arize.Config{APIKey: "k"},
			wantCACert: "",
		},
		{
			name:       "explicit field",
			cfg:        arize.Config{APIKey: "k", SSLCACert: "/path/to/ca.crt"},
			wantCACert: "/path/to/ca.crt",
		},
		{
			name:       "ARIZE_SSL_CA_CERT env",
			cfg:        arize.Config{APIKey: "k"},
			envVars:    map[string]string{"ARIZE_SSL_CA_CERT": "/arize/ca.crt"},
			wantCACert: "/arize/ca.crt",
		},
		{
			name:       "SSL_CERT_FILE fallback",
			cfg:        arize.Config{APIKey: "k"},
			envVars:    map[string]string{"SSL_CERT_FILE": "/etc/ssl/cert.pem"},
			wantCACert: "/etc/ssl/cert.pem",
		},
		{
			name:       "ARIZE_SSL_CA_CERT takes priority over SSL_CERT_FILE",
			cfg:        arize.Config{APIKey: "k"},
			envVars:    map[string]string{"ARIZE_SSL_CA_CERT": "/arize/ca.crt", "SSL_CERT_FILE": "/etc/ssl/cert.pem"},
			wantCACert: "/arize/ca.crt",
		},
		{
			name:        "SSLCACert + InsecureSkipVerify mutually exclusive",
			cfg:         arize.Config{APIKey: "k", SSLCACert: "/path/ca.crt", InsecureSkipVerify: true},
			wantErrText: "mutually exclusive",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clear CA-cert env vars so the case starts hermetic — the Bazel
			// test sandbox sets SSL_CERT_FILE, which the resolution falls back
			// to and would otherwise leak into the "default empty" case.
			t.Setenv("ARIZE_SSL_CA_CERT", "")
			t.Setenv("SSL_CERT_FILE", "")
			for k, v := range tt.envVars {
				t.Setenv(k, v)
			}
			resolved := mustResolve(t, tt.cfg)
			err := resolved.Validate()
			if tt.wantErrText != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErrText) {
					t.Errorf("Validate: want error containing %q, got %v", tt.wantErrText, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("Validate: unexpected error: %v", err)
			}
			if resolved.SSLCACert != tt.wantCACert {
				t.Errorf("SSLCACert: want %q, got %q", tt.wantCACert, resolved.SSLCACert)
			}
		})
	}
}

func TestConfig_ProxyURL(t *testing.T) {
	tests := []struct {
		name         string
		cfg          arize.Config
		envVars      map[string]string
		wantProxyURL string
	}{
		{
			name:         "default empty",
			cfg:          arize.Config{APIKey: "k"},
			wantProxyURL: "",
		},
		{
			name:         "explicit field",
			cfg:          arize.Config{APIKey: "k", ProxyURL: "http://proxy.corp:8080"},
			wantProxyURL: "http://proxy.corp:8080",
		},
		{
			name:         "ARIZE_PROXY_URL env",
			cfg:          arize.Config{APIKey: "k"},
			envVars:      map[string]string{"ARIZE_PROXY_URL": "http://arize-proxy:3128"},
			wantProxyURL: "http://arize-proxy:3128",
		},
		{
			// HTTPS_PROXY and HTTP_PROXY are intentionally NOT read into ProxyURL.
			// They are honoured natively by http.DefaultTransport (which respects
			// NO_PROXY), so baking them into the struct would silently break NO_PROXY.
			name:         "HTTPS_PROXY does not set ProxyURL",
			cfg:          arize.Config{APIKey: "k"},
			envVars:      map[string]string{"HTTPS_PROXY": "http://system-proxy:8080"},
			wantProxyURL: "",
		},
		{
			name:         "HTTP_PROXY does not set ProxyURL",
			cfg:          arize.Config{APIKey: "k"},
			envVars:      map[string]string{"HTTP_PROXY": "http://fallback-proxy:8080"},
			wantProxyURL: "",
		},
		{
			name:         "ARIZE_PROXY_URL takes priority over HTTPS_PROXY",
			cfg:          arize.Config{APIKey: "k"},
			envVars:      map[string]string{"ARIZE_PROXY_URL": "http://arize-proxy:3128", "HTTPS_PROXY": "http://system-proxy:8080"},
			wantProxyURL: "http://arize-proxy:3128",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for k, v := range tt.envVars {
				t.Setenv(k, v)
			}
			resolved := mustResolve(t, tt.cfg)
			if resolved.ProxyURL != tt.wantProxyURL {
				t.Errorf("ProxyURL: want %q, got %q", tt.wantProxyURL, resolved.ProxyURL)
			}
		})
	}
}

func TestConfig_ClientCert(t *testing.T) {
	const pemValue = "-----BEGIN PRIVATE KEY-----\nMIIEsecret\n-----END PRIVATE KEY-----"
	tests := []struct {
		name        string
		cfg         arize.Config
		envVars     map[string]string
		wantCert    string
		wantKey     string
		wantErrIs   error
		wantErrText string
	}{
		{
			name: "neither set",
			cfg:  arize.Config{APIKey: "k"},
		},
		{
			name:     "explicit fields",
			cfg:      arize.Config{APIKey: "k", ClientCert: "/certs/client.crt", ClientKey: "/certs/client.key"},
			wantCert: "/certs/client.crt",
			wantKey:  "/certs/client.key",
		},
		{
			name:     "env vars",
			cfg:      arize.Config{APIKey: "k"},
			envVars:  map[string]string{"ARIZE_CLIENT_CERT": "/env/client.crt", "ARIZE_CLIENT_KEY": "/env/client.key"},
			wantCert: "/env/client.crt",
			wantKey:  "/env/client.key",
		},
		{
			name:     "explicit fields win over env vars",
			cfg:      arize.Config{APIKey: "k", ClientCert: "/certs/client.crt", ClientKey: "/certs/client.key"},
			envVars:  map[string]string{"ARIZE_CLIENT_CERT": "/env/client.crt", "ARIZE_CLIENT_KEY": "/env/client.key"},
			wantCert: "/certs/client.crt",
			wantKey:  "/certs/client.key",
		},
		{
			name:     "explicit fields are trimmed",
			cfg:      arize.Config{APIKey: "k", ClientCert: " /certs/client.crt\n", ClientKey: "\t/certs/client.key "},
			wantCert: "/certs/client.crt",
			wantKey:  "/certs/client.key",
		},
		{
			name:      "whitespace-only key counts as unset",
			cfg:       arize.Config{APIKey: "k", ClientCert: "/certs/client.crt", ClientKey: "  "},
			wantErrIs: arize.ErrIncompleteClientCert,
		},
		{
			name:      "cert without key",
			cfg:       arize.Config{APIKey: "k", ClientCert: "/certs/client.crt"},
			wantErrIs: arize.ErrIncompleteClientCert,
		},
		{
			name:      "key without cert via env",
			cfg:       arize.Config{APIKey: "k"},
			envVars:   map[string]string{"ARIZE_CLIENT_KEY": "/env/client.key"},
			wantErrIs: arize.ErrIncompleteClientCert,
		},
		{
			name:        "PEM content instead of key path",
			cfg:         arize.Config{APIKey: "k", ClientCert: "/certs/client.crt", ClientKey: pemValue},
			wantErrText: "client_key must be a path",
		},
		{
			name:        "PEM content instead of cert path",
			cfg:         arize.Config{APIKey: "k", ClientCert: pemValue, ClientKey: "/certs/client.key"},
			wantErrText: "client_cert must be a path",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("ARIZE_CLIENT_CERT", "")
			t.Setenv("ARIZE_CLIENT_KEY", "")
			for k, v := range tt.envVars {
				t.Setenv(k, v)
			}
			resolved := mustResolve(t, tt.cfg)
			if strings.Contains(resolved.String(), "-----BEGIN") {
				t.Errorf("String() leaked PEM content: %s", resolved.String())
			}
			err := resolved.Validate()
			if tt.wantErrIs != nil || tt.wantErrText != "" {
				if err == nil {
					t.Fatal("Validate: want error, got nil")
				}
				if tt.wantErrIs != nil && !errors.Is(err, tt.wantErrIs) {
					t.Errorf("Validate: want errors.Is %v, got %v", tt.wantErrIs, err)
				}
				if tt.wantErrText != "" && !strings.Contains(err.Error(), tt.wantErrText) {
					t.Errorf("Validate: want error containing %q, got %v", tt.wantErrText, err)
				}
				if strings.Contains(err.Error(), "-----BEGIN") {
					t.Errorf("Validate error leaked PEM content: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("Validate: unexpected error: %v", err)
			}
			if resolved.ClientCert != tt.wantCert {
				t.Errorf("ClientCert: want %q, got %q", tt.wantCert, resolved.ClientCert)
			}
			if resolved.ClientKey != tt.wantKey {
				t.Errorf("ClientKey: want %q, got %q", tt.wantKey, resolved.ClientKey)
			}
		})
	}
}

func TestConfig_PublicRegions(t *testing.T) {
	tests := []struct {
		name  string
		input arize.Region
		want  arize.Region
	}{
		{"US constant", arize.RegionUS, arize.RegionUSCentral},
		{"EU constant", arize.RegionEU, arize.RegionEUWest},
		{"CA constant", arize.RegionCA, arize.RegionCACentral},
		{"US alias", "US", arize.RegionUS},
		{"US lowercase", "us", arize.RegionUS},
		{"EU alias", "EU", arize.RegionEU},
		{"EU lowercase", "eu", arize.RegionEU},
		{"CA alias", "CA", arize.RegionCA},
		{"CA lowercase", "ca", arize.RegionCA},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, source := range []string{"argument", "environment"} {
				t.Run(source, func(t *testing.T) {
					cfg := arize.Config{APIKey: "test-key"}
					if source == "environment" {
						t.Setenv("ARIZE_REGION", string(tt.input))
					} else {
						cfg.Region = tt.input
					}
					resolved := mustResolve(t, cfg)
					if err := resolved.Validate(); err != nil {
						t.Fatal(err)
					}
					if resolved.Region != tt.want {
						t.Errorf("region: got %q, want %q", resolved.Region, tt.want)
					}
					endpoints, ok := arize.RegionEndpointsFor(tt.input)
					if !ok {
						t.Fatal("accepted region has no endpoints")
					}
					if resolved.APIHost != "api."+string(tt.want)+".arize.com" ||
						resolved.OTLPHost != endpoints.OTLPHost ||
						resolved.FlightHost != endpoints.FlightHost {
						t.Errorf("unexpected region endpoints: %s", resolved)
					}
				})
			}
		})
	}
}

func TestConfig_UnavailableRegions(t *testing.T) {
	tests := []struct {
		name   string
		region arize.Region
	}{
		{"AWS deployment", "us-east-1b"},
		{"AWS native region", "us-east-1"},
		{"unknown region", "invalid"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, ok := arize.RegionEndpointsFor(tt.region); ok {
				t.Error("unavailable region has endpoints")
			}
			for _, source := range []string{"argument", "environment"} {
				t.Run(source, func(t *testing.T) {
					cfg := arize.Config{APIKey: "test-key"}
					if source == "environment" {
						t.Setenv("ARIZE_REGION", string(tt.region))
					} else {
						cfg.Region = tt.region
					}
					if _, err := cfg.Resolve(); err == nil {
						t.Fatal("unavailable region accepted")
					}
				})
			}
		})
	}
}
