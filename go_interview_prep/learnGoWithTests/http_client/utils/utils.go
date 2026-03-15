package utils

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log"
	"net/http"
	"os"
)

func getTLSVersion(version uint16) string {
	switch version {
	case tls.VersionTLS10:
		return "TLS 1.0"
	case tls.VersionTLS11:
		return "TLS 1.1"
	case tls.VersionTLS12:
		return "TLS 1.2"
	case tls.VersionTLS13:
		return "TLS 1.3"
	default:
		return fmt.Sprintf("Unknown version: %d", version)
	}
}

func LogRequestDetails(r *http.Request) {
	httpVersion := r.Proto
	log.Printf("HTTP Version: %s", httpVersion)

	if r.TLS != nil {
		tlsVersion := getTLSVersion(r.TLS.Version)
		log.Printf("TLS Version: %s", tlsVersion)
	} else {
		log.Println("TLS not used")
	}
}

func LoadClientCAs(filepath string) *x509.CertPool {
	clientCAs := x509.NewCertPool()
	caCert, err := os.ReadFile(filepath)
	if err != nil {
		log.Fatalf("Failed to read %s: %v", filepath, err)
	}
	clientCAs.AppendCertsFromPEM(caCert)

	return clientCAs
}

// func loadFilePath(certsFolder embed.FS, files ...string) string {
// 	file, err := certsFolder.ReadFile(filepath.Join(files...))
// 	if err != nil {
// 		log.Fatalln(err)
// 	}
// 	return string(file)
// }
