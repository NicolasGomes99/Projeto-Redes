package main

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/nettojulio/argos-net-mapper/internal/models"
)

func TestTruncate(t *testing.T) {
	str := "Um texto muito longo que deve ser cortado"
	res := truncate(str, 10)
	if res != "Um text..." {
		t.Errorf("Esperado 'Um text...', recebido '%s'", res)
	}

	strCurto := "Curto"
	if truncate(strCurto, 10) != "Curto" {
		t.Errorf("Não deveria truncar texto curto")
	}
}

func TestImprimirTabela(t *testing.T) {
	d1 := &models.Dispositivo{
		MAC:       "00:11:22:33:44:55",
		IP:        "192.168.1.10",
		Hostname:  "TestePC",
		Vendor:    "Mock Inc",
		Portas:    []int{80, 443},
		InfoExtra: []string{"HTTP", "mDNS"},
	}

	d2 := &models.Dispositivo{
		MAC:       "AA:BB:CC:DD:EE:FF",
		IP:        "192.168.1.11",
		Hostname:  "",
		Vendor:    "",
		Portas:    []int{},
		InfoExtra: []string{},
	}

	var buf bytes.Buffer
	imprimirTabela([]*models.Dispositivo{d1, d2}, &buf)

	output := buf.String()
	if !strings.Contains(output, "00:11:22:33:44:55") {
		t.Errorf("A saída não contém o MAC do d1")
	}
	if !strings.Contains(output, "80, 443") {
		t.Errorf("A saída não contém as portas")
	}
	if !strings.Contains(output, "HTTP | mDNS") {
		t.Errorf("A saída não contém InfoExtra")
	}
}

func TestRun_ErrorDB(t *testing.T) {
	var buf bytes.Buffer
	code := run(context.Background(), &buf, "file:/invalido?mode=ro", true, false, "")
	if code != 1 {
		t.Errorf("Esperado código 1 ao falhar no banco, recebido %d", code)
	}
}

func TestRun_GracefulShutdown(t *testing.T) {
	var buf bytes.Buffer
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	code := run(ctx, &buf, ":memory:", false, false, "")
	if code != 0 {
		t.Errorf("Esperado código 0 no shutdown imediato, recebido %d", code)
	}
}
