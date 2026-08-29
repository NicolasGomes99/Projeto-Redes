package enricher

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestIsUselessName(t *testing.T) {
	mac := "ac:cc:fc:1d:47:b8"

	if !IsUselessName("acccfc1d47b8", mac) {
		t.Errorf("Deveria considerar o nome acccfc1d47b8 como inútil")
	}

	if !IsUselessName("amazon-acccfc1d47b8", mac) {
		t.Errorf("Deveria considerar o nome amazon-acccfc1d47b8 como inútil")
	}

	if IsUselessName("Echo Dot da Sala", mac) {
		t.Errorf("Nomes reais não devem ser considerados inúteis")
	}

	if IsUselessName("", mac) || IsUselessName("-", mac) {
		t.Errorf("Nomes vazios devem retornar falso")
	}
}

func TestGetHTTPTitle(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Server", "TestServer/1.0")
		_, _ = fmt.Fprintln(w, "<html><head><title>Página</title></head><body>Olá</body></html>")
	}))
	defer ts.Close()

	host := strings.TrimPrefix(ts.URL, "http://")
	title := getHTTPTitle(host)

	if title != "TestServer/1.0" {
		t.Errorf("Esperado 'TestServer/1.0', recebido '%s'", title)
	}
}

func TestCheckPort(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = l.Close() }()

	port := l.Addr().(*net.TCPAddr).Port

	if !checkPort("127.0.0.1", port) {
		t.Errorf("Deveria detectar a porta %d como aberta", port)
	}

	if checkPort("127.0.0.1", port+1) {
		t.Errorf("Não deveria detectar a porta %d como aberta", port+1)
	}
}
