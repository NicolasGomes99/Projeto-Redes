package network

import (
	"encoding/binary"
	"fmt"
	"net"
)

func GerarListaIPs(cidr string) []string {
	var ips []string
	ip, ipnet, err := net.ParseCIDR(cidr)
	if err != nil {
		return ips
	}
	for ip := ip.Mask(ipnet.Mask); ipnet.Contains(ip); inc(ip) {
		ips = append(ips, ip.String())
	}
	if len(ips) > 2 {
		return ips[1 : len(ips)-1]
	}
	return ips
}

func inc(ip net.IP) {
	for j := len(ip) - 1; j >= 0; j-- {
		ip[j]++
		if ip[j] > 0 {
			break
		}
	}
}

func IpToInt(ipStr string) int64 {
	ip := net.ParseIP(ipStr).To4()
	if ip == nil {
		return 0
	}
	return int64(binary.BigEndian.Uint32(ip))
}

func ObterMeuIP(iface *net.Interface) net.IP {
	addrs, _ := iface.Addrs()
	for _, a := range addrs {
		if ipnet, ok := a.(*net.IPNet); ok && !ipnet.IP.IsLoopback() && ipnet.IP.To4() != nil {
			return ipnet.IP
		}
	}
	return nil
}

func ObterInterfaceAtiva() (*net.Interface, string, error) {
	// Tenta descobrir o IP local atrelado ao Gateway Padrão (Saída para Internet)
	var meuIPReal net.IP
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err == nil {
		meuIPReal = conn.LocalAddr().(*net.UDPAddr).IP
		_ = conn.Close()
	}

	ifaces, err := net.Interfaces()
	if err != nil {
		return nil, "", err
	}

	// Procura a placa de rede correspondente
	for _, i := range ifaces {
		addrs, err := i.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			var ip net.IP
			var mask net.IPMask
			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
				mask = v.Mask
			case *net.IPAddr:
				ip = v.IP
				mask = ip.DefaultMask()
			}

			// Ignora IPv6 e Loopback
			if ip == nil || ip.IsLoopback() || ip.To4() == nil {
				continue
			}

			// Se conseguir o IP via Rota Padrão: correspondência exata
			if meuIPReal != nil {
				if ip.Equal(meuIPReal) {
					ones, _ := mask.Size()
					return &i, fmt.Sprintf("%s/%d", ip.String(), ones), nil
				}
				continue
			}

			// Se offline, pega a primeira placa real (ignorando virtuais)
			nomeIface := i.Name
			if len(nomeIface) > 2 {
				prefixo := nomeIface[:2]
				if prefixo == "do" || prefixo == "ve" || prefixo == "br" || prefixo == "vm" || prefixo == "vb" {
					continue
				}
			}

			ones, _ := mask.Size()
			return &i, fmt.Sprintf("%s/%d", ip.String(), ones), nil
		}
	}
	return nil, "", fmt.Errorf("nenhuma placa de rede física/ativa conectada")
}
