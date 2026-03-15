package main

import (
	"crypto/tls"
	"fmt"
	"log"
	"net/http"
	"path/filepath"

	"github.com/Milua25/go_interview_prep/learnGoWithTests/http_client/utils"
	"golang.org/x/net/http2"
)

const serverAddr = "localhost:3000" // local server address || ":3000" to listen on all interfaces

// handler function that writes "Hello, World!" to the response writer
func writeHelloHandler(w http.ResponseWriter, r *http.Request) {
	utils.LogRequestDetails(r)
	_, err := fmt.Fprintf(w, "Hello, World!")
	if err != nil {
		log.Fatalln(err)
	}
}

func getOrderHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	utils.LogRequestDetails(r)
	_, err := fmt.Fprintf(w, "Order received")
	if err != nil {
		log.Fatalln(err)
	}
	log.Println("Order received")

	//w.WriteHeader(http.StatusOK)

}

func getUserHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	utils.LogRequestDetails(r)
	_, err := fmt.Fprintf(w, "User received")
	if err != nil {
		log.Fatalln(err)
	}
	//log the response
	log.Println("User received")
	//w.WriteHeader(http.StatusOK)
}

func main() {

	// client := &http.Client{}

	// resp, err := client.Get("https://www.google.com")
	// if err != nil {
	// 	panic(err)
	// }
	// defer resp.Body.Close()

	// body, err := io.ReadAll(resp.Body)
	// if err != nil {
	// 	panic(err)
	// }

	// fmt.Println(string(body))
	// fmt.Println("================================================")
	// fmt.Println(resp.Status)
	// fmt.Println("================================================")
	// fmt.Println(resp.Header)
	// fmt.Println("================================================")
	// fmt.Println(resp.ContentLength)
	// fmt.Println("================================================")
	// fmt.Println(resp.Proto)
	// fmt.Println("================================================")
	// fmt.Println(resp.Request.URL)
	// fmt.Println("================================================")
	// fmt.Println(resp.Request.Method)
	// fmt.Println("================================================")
	// fmt.Println(resp.Request.Header)
	// fmt.Println("================================================")
	// fmt.Println(resp.Request.Body)
	// fmt.Println("================================================")
	// fmt.Println(resp.Request.ContentLength)
	// fmt.Println("================================================")
	// fmt.Println(resp.Request.Proto)

	http.HandleFunc("/", writeHelloHandler)
	http.HandleFunc("/orders", getOrderHandler)
	http.HandleFunc("/users", getUserHandler)

	//start a server that listens and serves requests
	fmt.Printf("Starting Server... on port http://%s\n", serverAddr)

	// load TLS certificate and key
	certFile := filepath.Join("certs", "cert.pem")
	keyFile := filepath.Join("certs", "key.pem")

	//configure TLS server
	tlsConfig := &tls.Config{
		// Certificates: []tls.Certificate{tls.Certificate{Certificate: }},
		MinVersion: tls.VersionTLS12,
		ClientAuth: tls.RequireAndVerifyClientCert,
		ClientCAs:  utils.LoadClientCAs(filepath.Join("certs", "cert.pem")),
	}

	//create a custom HTTP server
	server := &http.Server{
		Addr:      serverAddr,
		TLSConfig: tlsConfig,
		Handler:   nil,
	}

	//Enable HTTP/2
	http2.ConfigureServer(server, &http2.Server{})
	err := server.ListenAndServeTLS(certFile, keyFile)
	if err != nil {
		log.Fatalln(err)
	}

	// http1/1 without TLS
	// err := http.ListenAndServe(serverAddr, nil)
	// if err != nil {
	// 	log.Fatalln(err)
	// }
}
