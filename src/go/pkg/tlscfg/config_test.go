// SPDX-License-Identifier: GPL-3.0-or-later

package tlscfg

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewClientTLSConfig(t *testing.T) {
	tests := map[string]struct {
		cfg     TLSConfig
		setup   func(t *testing.T) TLSConfig
		want    func(t *testing.T, got *tls.Config)
		wantErr bool
	}{
		"empty config returns nil without error": {
			cfg: TLSConfig{},
			want: func(t *testing.T, got *tls.Config) {
				assert.Nil(t, got)
			},
		},
		"insecure_skip_verify only": {
			cfg: TLSConfig{InsecureSkipVerify: true},
			want: func(t *testing.T, got *tls.Config) {
				require.NotNil(t, got)
				assert.True(t, got.InsecureSkipVerify)
				assert.Nil(t, got.RootCAs)
				assert.Empty(t, got.Certificates)
			},
		},
		"non-existent CA file returns error": {
			cfg:     TLSConfig{TLSCA: "/nonexistent/ca.pem"},
			wantErr: true,
		},
		"non-existent cert and key returns error": {
			cfg:     TLSConfig{TLSCert: "/nonexistent/cert.pem", TLSKey: "/nonexistent/key.pem"},
			wantErr: true,
		},
		"valid CA cert populates RootCAs": {
			setup: func(t *testing.T) TLSConfig {
				dir := t.TempDir()
				caPath := filepath.Join(dir, "ca.pem")
				writeTestCertOnly(t, caPath)
				return TLSConfig{TLSCA: caPath}
			},
			want: func(t *testing.T, got *tls.Config) {
				require.NotNil(t, got)
				assert.NotNil(t, got.RootCAs)
				assert.Empty(t, got.Certificates)
			},
		},
		"valid cert and key populates Certificates": {
			setup: func(t *testing.T) TLSConfig {
				dir := t.TempDir()
				certPath := filepath.Join(dir, "cert.pem")
				keyPath := filepath.Join(dir, "key.pem")
				writeTestCertAndKey(t, certPath, keyPath)
				return TLSConfig{TLSCert: certPath, TLSKey: keyPath}
			},
			want: func(t *testing.T, got *tls.Config) {
				require.NotNil(t, got)
				assert.Len(t, got.Certificates, 1)
				assert.Nil(t, got.RootCAs)
			},
		},
		"all options combined": {
			setup: func(t *testing.T) TLSConfig {
				dir := t.TempDir()
				caPath := filepath.Join(dir, "ca.pem")
				certPath := filepath.Join(dir, "cert.pem")
				keyPath := filepath.Join(dir, "key.pem")
				writeTestCertOnly(t, caPath)
				writeTestCertAndKey(t, certPath, keyPath)
				return TLSConfig{
					TLSCA:              caPath,
					TLSCert:            certPath,
					TLSKey:             keyPath,
					InsecureSkipVerify: true,
				}
			},
			want: func(t *testing.T, got *tls.Config) {
				require.NotNil(t, got)
				assert.NotNil(t, got.RootCAs)
				assert.Len(t, got.Certificates, 1)
				assert.True(t, got.InsecureSkipVerify)
			},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			cfg := test.cfg
			if test.setup != nil {
				cfg = test.setup(t)
			}

			got, err := NewTLSConfig(cfg)

			if test.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
				return
			}

			require.NoError(t, err)
			if test.want != nil {
				test.want(t, got)
			}
		})
	}
}

// writeTestCertOnly writes a PEM-encoded self-signed certificate (no key) to path.
func writeTestCertOnly(t *testing.T, path string) {
	t.Helper()
	certPEM, _ := generateSelfSignedCert(t)
	require.NoError(t, os.WriteFile(path, certPEM, 0600))
}

// writeTestCertAndKey writes a PEM cert file and a PEM key file.
func writeTestCertAndKey(t *testing.T, certPath, keyPath string) {
	t.Helper()
	certPEM, keyPEM := generateSelfSignedCert(t)
	require.NoError(t, os.WriteFile(certPath, certPEM, 0600))
	require.NoError(t, os.WriteFile(keyPath, keyPEM, 0600))
}

// generateSelfSignedCert creates an ephemeral ECDSA P-256 self-signed certificate.
func generateSelfSignedCert(t *testing.T) (certPEM, keyPEM []byte) {
	t.Helper()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)

	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "netdata-test"},
		NotBefore:    time.Now().Add(-time.Minute),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature,
		IsCA:         true,
	}

	certDER, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	require.NoError(t, err)

	certPEM = pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certDER})

	keyDER, err := x509.MarshalECPrivateKey(key)
	require.NoError(t, err)
	keyPEM = pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})

	return certPEM, keyPEM
}
