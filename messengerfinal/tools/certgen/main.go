package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"time"
)

const (
	certificateDirectory = "F:/nginx-1.31.11/conf/certs"
	certificateFileName  = "messenger.crt"
	privateKeyFileName   = "messenger.key"

	keySize             = 2048
	certificateLifetime = 365 * 24 * time.Hour
)

// main создаёт самоподписанный сертификат и сообщает, где сохранены файлы.
func main() {
	if err := generateCertificate(); err != nil {
		fmt.Fprintln(os.Stderr, "Не удалось создать сертификат:", err)
		os.Exit(1)
	}

	fmt.Println("Сертификат и ключ сохранены в", certificateDirectory)
}

// generateCertificate создаёт ключ и подписывает сертификат этим же ключом.
func generateCertificate() error {
	privateKey, err := rsa.GenerateKey(rand.Reader, keySize)
	if err != nil {
		return fmt.Errorf("создание ключа: %w", err)
	}

	serialLimit := new(big.Int).Lsh(big.NewInt(1), 128)
	serialNumber, err := rand.Int(rand.Reader, serialLimit)
	if err != nil {
		return fmt.Errorf("создание серийного номера: %w", err)
	}

	now := time.Now()

	template := x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			CommonName:   "messenger.local",
			Organization: []string{"Enigma Messenger Lab"},
		},

		NotBefore: now.Add(-5 * time.Minute),
		NotAfter:  now.Add(certificateLifetime),

		KeyUsage:    x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},

		DNSNames: []string{
			"localhost",
			"messenger.local",
			"docs.local",
		},

		IPAddresses: []net.IP{
			net.ParseIP("127.0.0.1"),
		},

		BasicConstraintsValid: true,
	}

	certificate, err := x509.CreateCertificate(
		rand.Reader,
		&template,
		&template,
		&privateKey.PublicKey,
		privateKey,
	)
	if err != nil {
		return fmt.Errorf("создание сертификата: %w", err)
	}

	if err := os.MkdirAll(certificateDirectory, 0700); err != nil {
		return fmt.Errorf("создание каталога: %w", err)
	}

	certificatePath := filepath.Join(
		certificateDirectory,
		certificateFileName,
	)

	if err := writePEM(
		certificatePath,
		"CERTIFICATE",
		certificate,
		0644,
	); err != nil {
		return err
	}

	privateKeyPath := filepath.Join(
		certificateDirectory,
		privateKeyFileName,
	)

	return writePEM(
		privateKeyPath,
		"RSA PRIVATE KEY",
		x509.MarshalPKCS1PrivateKey(privateKey),
		0600,
	)
}

// writePEM сохраняет двоичные данные в текстовом формате PEM, который читает nginx.
func writePEM(
	path string,
	blockType string,
	data []byte,
	permissions os.FileMode,
) error {
	content := pem.EncodeToMemory(&pem.Block{
		Type:  blockType,
		Bytes: data,
	})

	if err := os.WriteFile(path, content, permissions); err != nil {
		return fmt.Errorf("запись %s: %w", path, err)
	}

	return nil
}
