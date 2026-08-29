package db

import (
	"database/sql"
	"testing"

	_ "github.com/mattn/go-sqlite3"
	"github.com/nettojulio/argos-net-mapper/internal/models"
)

func setupTestDB(t *testing.T) {
	var err error
	database, err = sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("Erro ao criar banco em memória: %v", err)
	}

	query := `
	CREATE TABLE IF NOT EXISTS devices (
		mac TEXT PRIMARY KEY,
		ip TEXT,
		hostname TEXT,
		os_fingerprint TEXT,
		last_seen DATETIME
	);
	CREATE TABLE IF NOT EXISTS device_ports (
		mac TEXT,
		port INTEGER,
		protocol TEXT,
		FOREIGN KEY(mac) REFERENCES devices(mac)
	);
	CREATE TABLE IF NOT EXISTS device_services (
		mac TEXT,
		service_type TEXT,
		description TEXT,
		FOREIGN KEY(mac) REFERENCES devices(mac)
	);
	CREATE TABLE IF NOT EXISTS mac_vendors (
		prefix TEXT PRIMARY KEY,
		vendor TEXT,
		vendor_long TEXT
	);
	`
	_, err = database.Exec(query)
	if err != nil {
		t.Fatalf("Erro ao criar schema: %v", err)
	}
}

func TestUpsertDevicesBulk(t *testing.T) {
	setupTestDB(t)
	defer func() { _ = database.Close() }()

	d1 := &models.Dispositivo{
		MAC:      "00:11:22:33:44:55",
		IP:       "192.168.1.10",
		Hostname: "MeuPC",
		Vendor:   "Dell",
		Portas:   []int{80, 443},
	}

	UpsertDevicesBulk([]*models.Dispositivo{d1})

	var ip string
	err := database.QueryRow("SELECT ip FROM devices WHERE mac = ?", d1.MAC).Scan(&ip)
	if err != nil || ip != d1.IP {
		t.Errorf("Falha ao salvar/recuperar IP do dispositivo. Recebido: %s", ip)
	}

	var port int
	err = database.QueryRow("SELECT port FROM device_ports WHERE mac = ? AND port = 443", d1.MAC).Scan(&port)
	if err != nil || port != 443 {
		t.Errorf("Falha ao salvar portas do dispositivo")
	}
}

func TestIsOUIEmpty(t *testing.T) {
	setupTestDB(t)
	defer func() { _ = database.Close() }()

	if !IsOUIEmpty() {
		t.Errorf("OUI deveria estar vazio inicialmente")
	}
}

func TestInsertVendorsBulkAndGetVendor(t *testing.T) {
	setupTestDB(t)
	defer func() { _ = database.Close() }()

	vendors := map[string]VendorInfo{
		"00:11:22": {Short: "Cisco", Long: "Cisco Systems, Inc"},
		"AA:BB:CC": {Short: "Apple", Long: "Apple, Inc."},
	}
	_ = InsertVendorsBulk(vendors)

	if IsOUIEmpty() {
		t.Errorf("OUI não deveria estar vazio após inserção")
	}

	v := GetVendor("00:11:22:99:99:99")
	if v != "Cisco Systems, Inc" {
		t.Errorf("Esperado Cisco Systems, Inc; recebido %s", v)
	}

	v2 := GetVendor("FF:FF:FF:00:00:00")
	if v2 != "Desconhecido" {
		t.Errorf("Esperado Desconhecido; recebido %s", v2)
	}
}

func TestInicializarDB(t *testing.T) {
	dbConn, err := InicializarDB(":memory:")
	if err != nil {
		t.Fatalf("Falha ao inicializar DB com :memory:: %v", err)
	}
	defer func() { _ = dbConn.Close() }()

	if database == nil {
		t.Errorf("Variável global database não foi preenchida")
	}

	_, errFail := InicializarDB("file:/nao/existe/db.sqlite?mode=ro")
	if errFail == nil {
		t.Errorf("Deveria falhar ao abrir banco em local inexistente/somente leitura")
	}
}
