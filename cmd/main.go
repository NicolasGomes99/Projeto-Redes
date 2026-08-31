package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/nettojulio/argos-net-mapper/internal/db"
	"github.com/nettojulio/argos-net-mapper/internal/enricher"
	"github.com/nettojulio/argos-net-mapper/internal/models"
	"github.com/nettojulio/argos-net-mapper/internal/network"
	"github.com/nettojulio/argos-net-mapper/internal/oui"
	"github.com/nettojulio/argos-net-mapper/internal/web"
)

var Version = "development"

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	slog.Info(fmt.Sprintf("Iniciando Argos Net Mapper (versão: %s)...", Version))

	passive := flag.Bool("passive", false, "Habilita varredura passiva (modo sniffer stealth sem enviar pacotes)")
	webPort := flag.String("web", "8080", "Porta para hospedar o Web Dashboard (0 para desativar)")
	targetCIDR := flag.String("target", "", "Força o escaneamento de um CIDR específico (ex: 192.168.33.0/24) em vez da rede local")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if *webPort != "0" {
		go web.StartServer(ctx, *webPort)
	}

	code := run(ctx, os.Stdout, "./data/argos.db?_journal_mode=WAL&_busy_timeout=5000", false, *passive, *targetCIDR)
	os.Exit(code)
}

func run(ctx context.Context, out io.Writer, dsn string, runOnce bool, passive bool, targetCIDR string) int {
	// 1. Inicializa o Banco
	database, err := db.InicializarDB(dsn)
	if err != nil {
		slog.Error("Falha ao inicializar o banco de dados", "erro", err)
		return 1
	}
	defer func() { _ = database.Close() }()

	if err := oui.InitOUI(); err != nil {
		slog.Error("Erro ao inicializar base de fabricantes", "erro", err)
	}

	for {
		select {
		case <-ctx.Done():
			slog.Info("Sinal de parada recebido. Encerrando Argos de forma segura...")
			return 0
		default:
		}

		start := time.Now()
		slog.Info("[1/5] Detectando interface e range de IPs...")
		iface, cidr, err := network.ObterInterfaceAtiva()
		if err != nil {
			slog.Error("Não foi possível detectar rede ativa", "erro", err)
			return 1
		}

		if targetCIDR != "" {
			slog.Warn("OVERRIDE DE REDE ATIVADO", "novo_alvo", targetCIDR)
			cidr = targetCIDR
		}

		var dispositivos []*models.Dispositivo
		if passive {
			slog.Info("[2/5] MODO PASSIVO: Escutando tráfego silenciosamente...", "iface", iface.Name)
			dispositivos = network.ScanPassive(ctx, iface)
		} else {
			slog.Info("[2/5] Enviando pacotes ARP e ICMP Ping (Aguarde)...", "iface", iface.Name, "cidr", cidr)
			dispositivos = network.ScanHybrid(ctx, iface, cidr)
		}

		if len(dispositivos) > 0 {
			slog.Info("[3/5] Consultando OUI e fabricantes...")

			slog.Info("[4/5] Enriquecendo (DNS, mDNS, UPnP)...", "qtd", len(dispositivos))
			if !passive {
				enricher.EnrichAll(ctx, dispositivos)
			} else {
				slog.Info("      -> Bypassado (Modo Stealth Ativo)")
			}

			slog.Info("[5/5] Salvando resultados no banco de dados...")
			db.UpsertDevicesBulk(dispositivos)

			imprimirTabela(dispositivos, out)
		} else {
			slog.Warn("Nenhum dispositivo capturado no período.")
		}

		end := time.Since(start)
		slog.Info("Varredura concluída", "tempo_total", end)

		if runOnce {
			return 0
		}

		slog.Info("Aguardando 10 segundos para a próxima varredura. Pressione Ctrl+C para sair.")
		timer := time.NewTimer(10 * time.Second)
		select {
		case <-ctx.Done():
			timer.Stop()
			slog.Info("Encerramento solicitado durante a pausa.")
			return 0
		case <-timer.C:
		}
	}
}

func imprimirTabela(dispositivos []*models.Dispositivo, out io.Writer) {
	_, _ = fmt.Fprintln(out, "\n---------------------------------------------------------------------------------------------------------------------------------------------------")
	_, _ = fmt.Fprintf(out, "%-18s | %-16s | %-25s | %-18s | %-25s | %-15s | %s\n", "MAC", "IP", "Hostname", "OS (Fingerprint)", "Fabricante", "Portas Abertas", "Serviços Detectados")
	_, _ = fmt.Fprintln(out, "---------------------------------------------------------------------------------------------------------------------------------------------------")

	// Ordenar por IP para melhor visualização
	sort.Slice(dispositivos, func(i, j int) bool {
		return dispositivos[i].IP < dispositivos[j].IP
	})

	for _, d := range dispositivos {
		portasStr := "-"
		if len(d.Portas) > 0 {
			pStr := []string{}
			for _, p := range d.Portas {
				pStr = append(pStr, fmt.Sprintf("%d", p))
			}
			portasStr = strings.Join(pStr, ", ")
		}

		infoStr := "-"
		if len(d.InfoExtra) > 0 {
			infoStr = strings.Join(d.InfoExtra, " | ")
		}

		osStr := d.OSFingerprint
		if osStr == "" {
			osStr = "-"
		}

		_, _ = fmt.Fprintf(out, "%-18s | %-16s | %-25s | %-18s | %-25s | %-15s | %s\n",
			d.MAC,
			d.IP,
			truncate(d.Hostname, 25),
			truncate(osStr, 18),
			truncate(d.Vendor, 25),
			portasStr,
			infoStr,
		)
	}
	_, _ = fmt.Fprintln(out, "---------------------------------------------------------------------------------------------------------------------------------------------------")
}

func truncate(s string, max int) string {
	if len(s) > max {
		return s[:max-3] + "..."
	}
	return s
}
