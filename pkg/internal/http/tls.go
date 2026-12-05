package http

import (
	"crypto"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"fmt"

	"github.com/e-identification/bankid-go/pkg/configuration"

	"software.sslmate.com/src/go-pkcs12"
)

// NewTLSClientConfig initiates a new tls.Config.
func NewTLSClientConfig(configuration *configuration.Configuration) (*tls.Config, error) {
	caPool, err := createCertPool(configuration.Environment.Certificate)
	if err != nil {
		return nil, err
	}

	rpCert, err := createCertLeaf(configuration)
	if err != nil {
		return nil, err
	}

	// #nosec G402
	clientCfg := &tls.Config{
		Certificates: []tls.Certificate{*rpCert},
		ClientCAs:    caPool,
		RootCAs:      caPool,
	}

	return clientCfg, nil
}

func createCertPool(base64EncodedCertificate string) (*x509.CertPool, error) {
	certificate, err := base64.StdEncoding.DecodeString(base64EncodedCertificate)
	if err != nil {
		return nil, fmt.Errorf("could not decode the certificate. %w", err)
	}

	caPool := x509.NewCertPool()
	if !caPool.AppendCertsFromPEM(certificate) {
		return nil, fmt.Errorf("could not append CA Certificate to pool. Invalid base64EncodedCertificate")
	}

	return caPool, nil
}

func createCertLeaf(configuration *configuration.Configuration) (*tls.Certificate, error) {
	key, leaf, caCerts, err := pkcs12.DecodeChain(configuration.Pkcs12.Content, configuration.Pkcs12.Password)
	if err != nil {
		return nil, fmt.Errorf("unable to load pkcs12. %w", err)
	}

	chain := [][]byte{leaf.Raw}
	for _, caCert := range caCerts {
		chain = append(chain, caCert.Raw)
	}

	cert := &tls.Certificate{
		Certificate: chain,
		PrivateKey:  key.(crypto.PrivateKey),
		Leaf:        leaf,
	}

	return cert, nil
}
