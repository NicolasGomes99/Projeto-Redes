package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/nettojulio/argos-net-mapper/internal/db"
	"github.com/nettojulio/argos-net-mapper/internal/models"
)

func TestServeAPI(t *testing.T) {
	_, _ = db.InicializarDB(":memory:")

	d := []*models.Dispositivo{
		{
			IP:       "192.168.1.1",
			MAC:      "AA:BB:CC:DD:EE:FF",
			Hostname: "Router",
		},
	}
	db.UpsertDevicesBulk(d)

	req, err := http.NewRequest("GET", "/api/devices", nil)
	if err != nil {
		t.Fatal(err)
	}
	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(serveAPI)

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Status code errado: recebido %v, esperado %v", status, http.StatusOK)
	}

	var res []*models.Dispositivo
	if err := json.Unmarshal(rr.Body.Bytes(), &res); err != nil {
		t.Fatalf("Erro ao decodificar JSON: %v", err)
	}

	if len(res) != 1 {
		t.Errorf("Tamanho do array retornado errado: recebido %v, esperado 1", len(res))
	} else if res[0].IP != "192.168.1.1" {
		t.Errorf("IP errado: recebido %v, esperado 192.168.1.1", res[0].IP)
	}
}

func TestServeDashboard(t *testing.T) {
	req, err := http.NewRequest("GET", "/", nil)
	if err != nil {
		t.Fatal(err)
	}
	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(serveDashboard)

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Status code errado: recebido %v, esperado %v", status, http.StatusOK)
	}

	body := rr.Body.String()
	if len(body) == 0 {
		t.Errorf("Corpo da resposta vazio")
	}
}
