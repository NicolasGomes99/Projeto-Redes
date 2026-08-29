package oui

import (
	"bufio"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/nettojulio/argos-net-mapper/internal/db"
)

const (
	ficheiroManuf = "manuf.txt"
)

var urlManuf = "https://www.wireshark.org/download/automated/data/manuf"

func InitOUI() error {
	// Se a tabela já tiver dados, não precisa baixar nada!
	if !db.IsOUIEmpty() {
		return nil
	}

	slog.Info("Baixando banco de dados de fabricantes da Wireshark...")
	if err := downloadFile(ficheiroManuf, urlManuf); err != nil {
		return err
	}

	slog.Info("Processando e inserindo no SQLite (Isso pode levar alguns segundos)...")
	file, err := os.Open(ficheiroManuf)
	if err != nil {
		return err
	}
	defer func() {
		_ = file.Close()
		_ = os.Remove(ficheiroManuf)
	}()

	vendorsToInsert := make(map[string]db.VendorInfo)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		l := scanner.Text()

		// Remove comentários do fim da linha se houver
		if idx := strings.Index(l, "#"); idx != -1 {
			l = l[:idx]
		}
		l = strings.TrimSpace(l)
		if l == "" {
			continue
		}

		// O arquivo manuf.txt oficial separa os campos por tabulação (\t)
		parts := strings.Split(l, "\t")
		if len(parts) >= 2 {
			prefix := strings.TrimSpace(parts[0])
			if len(prefix) >= 8 {
				prefix = strings.ToUpper(prefix[0:8])
				short := strings.TrimSpace(parts[1])
				// Se o long não existir, o short será usado como long também
				long := short

				if len(parts) >= 3 {
					longStr := strings.TrimSpace(parts[2])
					if longStr != "" {
						long = longStr
					}
				}

				vendorsToInsert[prefix] = db.VendorInfo{
					Short: short,
					Long:  long,
				}
			}
		}
	}

	if err := db.InsertVendorsBulk(vendorsToInsert); err != nil {
		return err
	}

	fmt.Println("[OUI] Fabricantes inseridos com sucesso!")

	return nil
}

func downloadFile(filepath string, url string) error {
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	out, err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer func() { _ = out.Close() }()
	_, err = io.Copy(out, resp.Body)
	return err
}

func ObterVendor(mac net.HardwareAddr) string {
	return db.GetVendor(mac.String())
}
