package network

import (
	"testing"
)

func TestGerarListaIPs(t *testing.T) {
	// A sub-rede /29 possui 8 IPs no total (1 de rede, 1 de broadcast, 6 úteis)
	ips := GerarListaIPs("192.168.1.0/29")

	if len(ips) != 6 {
		t.Fatalf("Esperado 6 IPs úteis, recebido %d", len(ips))
	}

	if ips[0] != "192.168.1.1" {
		t.Errorf("Primeiro IP incorreto: esperado 192.168.1.1, recebido %s", ips[0])
	}

	if ips[len(ips)-1] != "192.168.1.6" {
		t.Errorf("Último IP incorreto: esperado 192.168.1.6, recebido %s", ips[len(ips)-1])
	}
}

func TestIpToInt(t *testing.T) {
	val := IpToInt("0.0.0.1")
	if val != 1 {
		t.Errorf("Esperado 1, recebido %d", val)
	}

	val2 := IpToInt("255.255.255.255")
	if val2 != 4294967295 {
		t.Errorf("Esperado 4294967295, recebido %d", val2)
	}

	val3 := IpToInt("invalido")
	if val3 != 0 {
		t.Errorf("IP inválido deveria retornar 0, recebido %d", val3)
	}
}

func TestObterInterfaceAtiva(t *testing.T) {
	iface, _, err := ObterInterfaceAtiva()
	if err != nil {
		t.Skipf("Ignorando teste de interface (provavelmente sem rotas ativas ou offline): %v", err)
	}

	if iface == nil || iface.Name == "" {
		t.Errorf("Interface retornada é nula ou vazia")
	}
}

func TestObterMeuIP(t *testing.T) {
	iface, _, err := ObterInterfaceAtiva()
	if err == nil {
		ip := ObterMeuIP(iface)
		if ip == nil {
			t.Errorf("IP retornado nulo")
		}
	}
}
