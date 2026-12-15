// Copyright (c) 2021 The BFE Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package iprotocol_test

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"testing"
	"time"

	"github.com/bfenetworks/api-server/lib/xerror"
	"github.com/bfenetworks/api-server/model/ibasic"
	"github.com/bfenetworks/api-server/model/iprotocol"
	"github.com/bfenetworks/api-server/model/iversion_control"
)

type fakeTxn struct{}

func (fakeTxn) AtomExecute(ctx context.Context, do func(context.Context) error) error {
	return do(ctx)
}

func pstr(s string) *string { return &s }
func pbool(b bool) *bool    { return &b }

// selfSignedCertPEM generates a matching self-signed cert/key PEM pair
func selfSignedCertPEM(t *testing.T) (certPEM, keyPEM string) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate key failed: %v", err)
	}
	tmpl := x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "test"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:     []string{"example.com"},
	}
	der, err := x509.CreateCertificate(rand.Reader, &tmpl, &tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("create certificate failed: %v", err)
	}
	certPEM = string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatalf("marshal key failed: %v", err)
	}
	keyPEM = string(pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}))

	// sanity: pair must be loadable
	if _, err := tls.X509KeyPair([]byte(certPEM), []byte(keyPEM)); err != nil {
		t.Fatalf("generated pair invalid: %v", err)
	}
	return certPEM, keyPEM
}

type fakeCertificateStorager struct {
	certs map[string]*iprotocol.Certificate
}

func newFakeCertificateStorager() *fakeCertificateStorager {
	return &fakeCertificateStorager{certs: map[string]*iprotocol.Certificate{}}
}

func (f *fakeCertificateStorager) FetchCertificates(ctx context.Context, param *iprotocol.CertificateFilter) ([]*iprotocol.Certificate, error) {
	rst := []*iprotocol.Certificate{}
	for _, one := range f.certs {
		if param != nil {
			if param.CertName != nil && *param.CertName != one.CertName {
				continue
			}
			if param.IsDefault != nil && *param.IsDefault != one.IsDefault {
				continue
			}
		}
		rst = append(rst, one)
	}
	return rst, nil
}

func (f *fakeCertificateStorager) CreateCertificate(ctx context.Context, param *iprotocol.CertificateParam) error {
	f.certs[*param.CertName] = &iprotocol.Certificate{
		CertName:     *param.CertName,
		Description:  derefStr(param.Description),
		IsDefault:    derefBool(param.IsDefault),
		CertFileName: derefStr(param.CertFileName),
		CertFilePath: derefStr(param.CertFilePath),
		KeyFileName:  derefStr(param.KeyFileName),
		KeyFilePath:  derefStr(param.KeyFilePath),
		ExpiredDate:  derefStr(param.ExpiredDate),
	}
	return nil
}

func (f *fakeCertificateStorager) UpdateCertificate(ctx context.Context, old *iprotocol.Certificate, param *iprotocol.CertificateParam) error {
	one, ok := f.certs[old.CertName]
	if !ok {
		return xerror.WrapRecordNotExist("Certificate")
	}
	if param.IsDefault != nil {
		one.IsDefault = *param.IsDefault
	}
	if param.Description != nil {
		one.Description = *param.Description
	}
	return nil
}

func (f *fakeCertificateStorager) DeleteCertificate(ctx context.Context, cert *iprotocol.Certificate) error {
	delete(f.certs, cert.CertName)
	return nil
}

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func derefBool(b *bool) bool {
	if b == nil {
		return false
	}
	return *b
}

type fakeExtraFileStorager struct{}

func (fakeExtraFileStorager) CreateExtraFile(ctx context.Context, p *ibasic.Product, params ...*ibasic.ExtraFileParam) error {
	return nil
}
func (fakeExtraFileStorager) DeleteExtraFile(ctx context.Context, filter *ibasic.ExtraFileFilter) error {
	return nil
}
func (fakeExtraFileStorager) FetchExtraFiles(ctx context.Context, filter *ibasic.ExtraFileFilter) ([]*ibasic.ExtraFile, error) {
	return nil, nil
}

func newCertManager(fs *fakeCertificateStorager) *iprotocol.CertificateManager {
	return iprotocol.NewCertificateManager(
		fakeTxn{}, fs,
		iversion_control.NewVersionControllerManager(fakeTxn{}, &fakeVersionControlStorager{}),
		fakeExtraFileStorager{},
	)
}

type fakeVersionControlStorager struct{}

func (fakeVersionControlStorager) UpsertConfigLastExportedVersion(ctx context.Context, ed *iversion_control.ExportData) (string, error) {
	return ed.CalculateVersion()
}

func newCertParam(certPEM, keyPEM string, isDefault bool) *iprotocol.CertificateParam {
	return &iprotocol.CertificateParam{
		CertName:        pstr("cert_demo"),
		Description:     pstr("abc"),
		IsDefault:       pbool(isDefault),
		CertFileName:    pstr("cert_demo.crt"),
		CertFilePath:    pstr("/cert/cert_demo.crt"),
		CertFileContent: pstr(certPEM),
		KeyFileName:     pstr("cert_demo.key"),
		KeyFilePath:     pstr("/cert/cert_demo.key"),
		KeyFileContent:  pstr(keyPEM),
		ExpiredDate:     pstr("2030-01-01 00:00:00"),
	}
}

func TestCertificateLifecycle(t *testing.T) {
	certPEM, keyPEM := selfSignedCertPEM(t)
	fs := newFakeCertificateStorager()
	manager := newCertManager(fs)
	ctx := context.Background()

	if err := manager.CreateCertificate(ctx, newCertParam(certPEM, keyPEM, true)); err != nil {
		t.Fatalf("CreateCertificate failed: %v", err)
	}

	list, err := manager.FetchCertificates(ctx, &iprotocol.CertificateFilter{CertName: pstr("cert_demo")})
	if err != nil || len(list) != 1 {
		t.Fatalf("want 1 cert, got %d, err: %v", len(list), err)
	}

	// set another cert as default: old default becomes non-default
	certPEM2, keyPEM2 := selfSignedCertPEM(t)
	p2 := newCertParam(certPEM2, keyPEM2, true)
	p2.CertName = pstr("cert_demo2")
	p2.CertFileName = pstr("cert_demo2.crt")
	p2.CertFilePath = pstr("/cert/cert_demo2.crt")
	p2.KeyFileName = pstr("cert_demo2.key")
	p2.KeyFilePath = pstr("/cert/cert_demo2.key")
	if err := manager.CreateCertificate(ctx, p2); err != nil {
		t.Fatalf("CreateCertificate failed: %v", err)
	}
	if err := manager.UpdateAsDefaultCertificate(ctx, list[0]); err != nil {
		t.Fatalf("UpdateAsDefaultCertificate failed: %v", err)
	}

	defs, err := manager.FetchCertificates(ctx, &iprotocol.CertificateFilter{IsDefault: pbool(true)})
	if err != nil || len(defs) != 1 || defs[0].CertName != "cert_demo" {
		t.Fatalf("want exactly one default cert (cert_demo), got %v, err: %v", defs, err)
	}
}

func TestCertificateCreateInvalidPair(t *testing.T) {
	fs := newFakeCertificateStorager()
	manager := newCertManager(fs)

	p := newCertParam("not-a-pem", "not-a-pem", true)
	err := manager.CreateCertificate(context.Background(), p)
	if err == nil {
		t.Fatal("want invalid cert pair error, got nil")
	}
	if rr := xerror.Resolve(err); rr.ErrNo != 422 {
		t.Fatalf("want ErrNo 422, got %d", rr.ErrNo)
	}
}

func TestCertificateDeleteDefaultRejected(t *testing.T) {
	certPEM, keyPEM := selfSignedCertPEM(t)
	fs := newFakeCertificateStorager()
	manager := newCertManager(fs)
	ctx := context.Background()

	if err := manager.CreateCertificate(ctx, newCertParam(certPEM, keyPEM, true)); err != nil {
		t.Fatalf("CreateCertificate failed: %v", err)
	}
	list, _ := manager.FetchCertificates(ctx, nil)
	if err := manager.DeleteCertificate(ctx, list[0]); err == nil {
		t.Fatal("want delete default cert error, got nil")
	}
}
