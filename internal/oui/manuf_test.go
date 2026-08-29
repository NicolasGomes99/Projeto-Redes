package oui

import (
	"fmt"
	"github.com/nettojulio/argos-net-mapper/internal/db"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestInitOUIAndParse(t *testing.T) {
	// Inicializar banco em memória
	dbConn, err := db.InicializarDB(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = dbConn.Close() }()

	// Mock do servidor da Wireshark
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprintln(w, "00:50:56\tVMware\tVMware, Inc.")
		_, _ = fmt.Fprintln(w, "00:0C:29\tVMware\tVMware, Inc.")
	}))
	defer ts.Close()

	// Substitui a URL global para o teste
	urlManuf = ts.URL

	// Executa InitOUI, que deve baixar e preencher o banco
	err = InitOUI()
	if err != nil {
		t.Fatalf("InitOUI falhou: %v", err)
	}

	// Verifica se a tabela já possui dados (não deve baixar na segunda vez)
	err = InitOUI()
	if err != nil {
		t.Fatalf("InitOUI falhou na segunda chamada (early return): %v", err)
	}

	mac, _ := net.ParseMAC("00:50:56:00:00:00")
	vendor := ObterVendor(mac)
	if vendor != "VMware, Inc." {
		t.Errorf("Esperado VMware, Inc., recebido %s", vendor)
	}
}
