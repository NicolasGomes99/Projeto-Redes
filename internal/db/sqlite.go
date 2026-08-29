package db

import (
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/nettojulio/argos-net-mapper/internal/models"
)

var database *sql.DB

func InicializarDB(dsn string) (*sql.DB, error) {
	var err error

	if dsn != ":memory:" {
		dir := filepath.Dir(dsn)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("falha ao criar diretorio db: %w", err)
		}
	}
	database, err = sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, err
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
		return nil, err
	}

	_, _ = database.Exec("ALTER TABLE mac_vendors ADD COLUMN vendor_long TEXT;")

	slog.Info("Banco de dados SQLite pronto", "caminho", "data/argos.db")
	return database, nil
}

// UpsertDevicesBulk insere ou atualiza múltiplos dispositivos em uma única transação
func UpsertDevicesBulk(devices []*models.Dispositivo) {
	if database == nil || len(devices) == 0 {
		return
	}

	tx, err := database.Begin()
	if err != nil {
		slog.Error("Erro ao iniciar transação no Upsert", "erro", err)
		return
	}

	defer func() { _ = tx.Rollback() }()

	stmtDev, err := tx.Prepare(`
		INSERT INTO devices (mac, ip, hostname, os_fingerprint, last_seen) 
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(mac) DO UPDATE SET 
			ip=excluded.ip, 
			hostname=excluded.hostname, 
			os_fingerprint=CASE WHEN excluded.os_fingerprint != '' THEN excluded.os_fingerprint ELSE devices.os_fingerprint END,
			last_seen=excluded.last_seen;
	`)
	if err != nil {
		slog.Error("Prepare stmtDev failed", "erro", err)
		return
	}
	defer func() { _ = stmtDev.Close() }()

	stmtDelPorts, err := tx.Prepare("DELETE FROM device_ports WHERE mac = ?")
	if err != nil {
		slog.Error("Prepare stmtDelPorts failed", "erro", err)
		return
	}
	defer func() { _ = stmtDelPorts.Close() }()

	stmtInsPorts, err := tx.Prepare("INSERT INTO device_ports (mac, port, protocol) VALUES (?, ?, ?)")
	if err != nil {
		slog.Error("Prepare stmtInsPorts failed", "erro", err)
		return
	}
	defer func() { _ = stmtInsPorts.Close() }()

	stmtDelServs, err := tx.Prepare("DELETE FROM device_services WHERE mac = ?")
	if err != nil {
		slog.Error("Prepare stmtDelServs failed", "erro", err)
		return
	}
	defer func() { _ = stmtDelServs.Close() }()

	stmtInsServs, err := tx.Prepare("INSERT INTO device_services (mac, service_type, description) VALUES (?, ?, ?)")
	if err != nil {
		slog.Error("Prepare stmtInsServs failed", "erro", err)
		return
	}
	defer func() { _ = stmtInsServs.Close() }()

	now := time.Now()
	for _, d := range devices {
		_, err := stmtDev.Exec(d.MAC, d.IP, d.Hostname, d.OSFingerprint, now)
		if err != nil {
			slog.Warn("Erro ao salvar device", "mac", d.MAC, "erro", err)
			continue
		}

		_, _ = stmtDelPorts.Exec(d.MAC)
		for _, p := range d.Portas {
			_, _ = stmtInsPorts.Exec(d.MAC, p, "tcp")
		}

		_, _ = stmtDelServs.Exec(d.MAC)
		for _, info := range d.InfoExtra {
			_, _ = stmtInsServs.Exec(d.MAC, "info", info)
		}
	}

	if err := tx.Commit(); err != nil {
		slog.Error("Erro ao comitar transação de dispositivos", "erro", err)
	}
}

type VendorInfo struct {
	Short string
	Long  string
}

func InsertVendorsBulk(vendors map[string]VendorInfo) error {
	if database == nil {
		return nil
	}

	tx, err := database.Begin()
	if err != nil {
		return err
	}

	stmt, err := tx.Prepare("INSERT OR REPLACE INTO mac_vendors (prefix, vendor, vendor_long) VALUES (?, ?, ?)")
	if err != nil {
		_ = tx.Rollback()
		return err
	}
	defer func() { _ = stmt.Close() }()

	for prefix, info := range vendors {
		_, err = stmt.Exec(prefix, info.Short, info.Long)
		if err != nil {
			_ = tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}

func GetVendor(mac string) string {
	if database == nil || len(mac) < 8 {
		return "Desconhecido"
	}
	prefix := strings.ToUpper(mac[0:8])

	var vendorShort sql.NullString
	var vendorLong sql.NullString
	err := database.QueryRow("SELECT vendor, vendor_long FROM mac_vendors WHERE prefix = ?", prefix).Scan(&vendorShort, &vendorLong)
	if err != nil {
		return "Desconhecido"
	}

	if vendorLong.Valid && vendorLong.String != "" {
		return vendorLong.String
	}
	if vendorShort.Valid && vendorShort.String != "" {
		return vendorShort.String
	}
	return "Desconhecido"
}

func IsOUIEmpty() bool {
	if database == nil {
		return true
	}
	var count int
	_ = database.QueryRow("SELECT COUNT(*) FROM mac_vendors").Scan(&count)
	return count == 0
}

// GetAllDevices retorna todos os dispositivos salvos com as respectivas portas e infos
func GetAllDevices() []*models.Dispositivo {
	if database == nil {
		return nil
	}

	query := `
		SELECT d.mac, d.ip, d.hostname, d.os_fingerprint, v.vendor, v.vendor_long 
		FROM devices d 
		LEFT JOIN mac_vendors v ON UPPER(SUBSTR(d.mac, 1, 8)) = v.prefix 
		ORDER BY d.ip ASC
	`
	rows, err := database.Query(query)
	if err != nil {
		return nil
	}
	defer func() { _ = rows.Close() }()

	deviceMap := make(map[string]*models.Dispositivo)
	var lista []*models.Dispositivo

	for rows.Next() {
		var d models.Dispositivo
		var vShort, vLong sql.NullString

		_ = rows.Scan(&d.MAC, &d.IP, &d.Hostname, &d.OSFingerprint, &vShort, &vLong)

		if vLong.Valid && vLong.String != "" {
			d.Vendor = vLong.String
		} else if vShort.Valid && vShort.String != "" {
			d.Vendor = vShort.String
		} else {
			d.Vendor = "Desconhecido"
		}

		deviceMap[d.MAC] = &d
		lista = append(lista, &d)
	}

	pRows, err2 := database.Query("SELECT mac, port FROM device_ports ORDER BY port ASC")
	if err2 == nil {
		for pRows.Next() {
			var mac string
			var p int
			_ = pRows.Scan(&mac, &p)
			if d, ok := deviceMap[mac]; ok {
				d.Portas = append(d.Portas, p)
			}
		}
		_ = pRows.Close()
	}

	infoRows, err3 := database.Query("SELECT mac, description FROM device_services")
	if err3 == nil {
		for infoRows.Next() {
			var mac, info string
			_ = infoRows.Scan(&mac, &info)
			if d, ok := deviceMap[mac]; ok {
				d.InfoExtra = append(d.InfoExtra, info)
			}
		}
		_ = infoRows.Close()
	}

	return lista
}
