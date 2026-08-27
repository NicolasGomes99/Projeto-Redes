package main

import (
	"fmt"
	"io"
	"net/http"
)

// Função que simula o recebimento do login
func loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		body, _ := io.ReadAll(r.Body)
		fmt.Printf("Recebido: %s\n", body)
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "Tentativa de login registrada.\n")
	} else {
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func main() {
	http.HandleFunc("/login", loginHandler)

	fmt.Println("Servidor rodando...")
	fmt.Println("HTTP na porta 8080 | HTTPS na porta 8443")

	// Inicia o servidor HTTP em uma Goroutine (processo paralelo em Go)
	go func() {
		err := http.ListenAndServe(":8080", nil)
		if err != nil {
			fmt.Println("Erro no HTTP:", err)
		}
	}()

	// Inicia o servidor HTTPS na linha de execução principal
	err := http.ListenAndServeTLS(":8443", "cert.pem", "key.pem", nil)
	if err != nil {
		fmt.Println("Erro no HTTPS:", err)
	}
}
