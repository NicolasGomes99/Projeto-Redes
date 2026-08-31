package network

import (
	"context"
	"log/slog"
	"net"
	"os"
	"runtime"
	"sort"
	"sync"
	"time"

	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"
	"github.com/google/gopacket/pcap"
	"github.com/nettojulio/argos-net-mapper/internal/models"
	"github.com/nettojulio/argos-net-mapper/internal/oui"
)

const SCAN_TIMEOUT = 15 * time.Second

func ScanPassive(parentCtx context.Context, iface *net.Interface) []*models.Dispositivo {
	pcapName, _ := getPcapInterfaceName(iface)
	handle, err := pcap.OpenLive(pcapName, 65536, true, 1*time.Second)
	if err != nil {
		errMsg := err.Error()
		if runtime.GOOS == "windows" {
			errMsg = "ERRO: Precisa rodar como Administrador.\nATENCAO: No Windows, é obrigatório instalar o Npcap (https://npcap.com/) para que o driver de captura de rede (wpcap.dll) funcione!\nDetalhes: " + errMsg
		} else {
			errMsg = "ERRO: Precisa rodar como root/admin.\n" + errMsg
		}
		_, _ = os.Stderr.WriteString("\n" + errMsg + "\n\n(A janela será fechada em 30 segundos...)\n")
		time.Sleep(30 * time.Second)
		os.Exit(1)
	}
	defer handle.Close()
	return ScanCore(parentCtx, handle, iface, "", true)
}

func ScanHybrid(parentCtx context.Context, iface *net.Interface, cidr string) []*models.Dispositivo {
	pcapName, _ := getPcapInterfaceName(iface)
	handle, err := pcap.OpenLive(pcapName, 65536, true, 1*time.Second)
	if err != nil {
		errMsg := err.Error()
		if runtime.GOOS == "windows" {
			errMsg = "ERRO: Precisa rodar como Administrador.\nATENCAO: No Windows, é obrigatório instalar o Npcap (https://npcap.com/) para que o driver de captura de rede (wpcap.dll) funcione!\nDetalhes: " + errMsg
		} else {
			errMsg = "ERRO: Precisa rodar como root/admin.\n" + errMsg
		}
		_, _ = os.Stderr.WriteString("\n" + errMsg + "\n\n(A janela será fechada em 30 segundos...)\n")
		time.Sleep(30 * time.Second)
		os.Exit(1)
	}
	defer handle.Close()
	return ScanCore(parentCtx, handle, iface, cidr, false)
}

func ScanCore(parentCtx context.Context, handle PacketHandle, iface *net.Interface, cidr string, passive bool) []*models.Dispositivo {
	meuIP := ObterMeuIP(iface)
	ipsAlvo := GerarListaIPs(cidr)

	found := make(map[string]*models.Dispositivo)
	var mu sync.Mutex

	var meuHostname string
	if h, err := os.Hostname(); err == nil {
		meuHostname = h + " (Local)"
	} else {
		meuHostname = "(Este Computador)"
	}

	if meuIP != nil {
		macStr := iface.HardwareAddr.String()
		macObj, _ := net.ParseMAC(macStr)
		found[meuIP.String()] = &models.Dispositivo{
			IP:       meuIP.String(),
			MAC:      macStr,
			Vendor:   oui.ObterVendor(macObj),
			Hostname: meuHostname, OSFingerprint: "Local (" + runtime.GOOS + ")",
		}
	}

	ctx, cancel := context.WithTimeout(parentCtx, SCAN_TIMEOUT)
	defer cancel()

	// LISTENER
	go func() {
		src := gopacket.NewPacketSource(handle, handle.LinkType())
		in := src.Packets()
		for {
			select {
			case <-ctx.Done():
				return
			case packet, ok := <-in:
				if !ok || packet == nil {
					return
				}
				arpLayer := packet.Layer(layers.LayerTypeARP)
				if arpLayer != nil {
					arp, _ := arpLayer.(*layers.ARP)
					if arp.Operation == layers.ARPReply || arp.Operation == layers.ARPRequest {
						if arp.ProtAddressSize != 4 {
							continue
						}
						ip := net.IP(arp.SourceProtAddress).String()
						mac := net.HardwareAddr(arp.SourceHwAddress).String()
						if ip == "0.0.0.0" {
							continue
						}

						mu.Lock()
						if _, exists := found[ip]; !exists {
							macObj, _ := net.ParseMAC(mac)
							found[ip] = &models.Dispositivo{
								IP: ip, MAC: mac, Vendor: oui.ObterVendor(macObj),
							}
						}
						mu.Unlock()
					}
				}

				icmpLayer := packet.Layer(layers.LayerTypeICMPv4)
				if icmpLayer != nil {
					ethLayer := packet.Layer(layers.LayerTypeEthernet)
					ipLayer := packet.Layer(layers.LayerTypeIPv4)
					if ethLayer != nil && ipLayer != nil {
						ipHeader, _ := ipLayer.(*layers.IPv4)
						ethHeader, _ := ethLayer.(*layers.Ethernet)
						ip := ipHeader.SrcIP.String()
						mac := ethHeader.SrcMAC.String()
						if ip == "0.0.0.0" {
							continue
						}

						mu.Lock()
						if _, exists := found[ip]; !exists {
							slog.Warn(" PACOTE INTER-VLAN INTERCEPTADO ", "IP_Alvo", ip, "MAC_Roteador", mac, "TTL_Lido", ipHeader.TTL)
							macObj, _ := net.ParseMAC(mac)
							found[ip] = &models.Dispositivo{
								IP: ip, MAC: mac, Vendor: oui.ObterVendor(macObj),
							}
						}

						if found[ip].OSFingerprint == "" {
							if ipHeader.TTL <= 64 {
								found[ip].OSFingerprint = "Linux/Android/Mac"
							} else if ipHeader.TTL <= 128 {
								found[ip].OSFingerprint = "Windows"
							} else {
								found[ip].OSFingerprint = "Network Appliance"
							}
						}
						mu.Unlock()
					}
				}
			}
		}
	}()

	// SENDER
	if !passive {
		go func() {
			eth := layers.Ethernet{
				SrcMAC:       iface.HardwareAddr,
				DstMAC:       net.HardwareAddr{0xff, 0xff, 0xff, 0xff, 0xff, 0xff},
				EthernetType: layers.EthernetTypeARP,
			}
			buf := gopacket.NewSerializeBuffer()
			opts := gopacket.SerializeOptions{FixLengths: true, ComputeChecksums: true}

			delay := time.Duration(1500/(len(ipsAlvo)+1)) * time.Millisecond
			if delay == 0 {
				delay = time.Duration(1500000/(len(ipsAlvo)+1)) * time.Microsecond
			}
			if delay > 10*time.Millisecond {
				delay = 10 * time.Millisecond
			}

		DisparoLoop:
			for i := 0; i < 4; i++ {
				for _, ipStr := range ipsAlvo {
					select {
					case <-ctx.Done():
						break DisparoLoop
					default:
						ipTarget := net.ParseIP(ipStr)

						// ARP Request
						arp := layers.ARP{
							AddrType: layers.LinkTypeEthernet, Protocol: layers.EthernetTypeIPv4,
							HwAddressSize: 6, ProtAddressSize: 4, Operation: layers.ARPRequest,
							SourceHwAddress: []byte(iface.HardwareAddr), SourceProtAddress: []byte(meuIP.To4()),
							DstHwAddress: []byte{0, 0, 0, 0, 0, 0}, DstProtAddress: []byte(ipTarget.To4()),
						}
						_ = gopacket.SerializeLayers(buf, opts, &eth, &arp)
						_ = handle.WritePacketData(buf.Bytes())

						// ICMP Ping
						ethICMP := layers.Ethernet{
							SrcMAC:       iface.HardwareAddr,
							DstMAC:       net.HardwareAddr{0xff, 0xff, 0xff, 0xff, 0xff, 0xff},
							EthernetType: layers.EthernetTypeIPv4,
						}
						ipL := layers.IPv4{
							SrcIP: meuIP, DstIP: ipTarget, Version: 4, TTL: 64, Protocol: layers.IPProtocolICMPv4,
						}
						icmpL := layers.ICMPv4{
							TypeCode: layers.CreateICMPv4TypeCode(layers.ICMPv4TypeEchoRequest, 0),
							Id:       uint16(os.Getpid() & 0xffff), Seq: 1,
						}
						_ = gopacket.SerializeLayers(buf, opts, &ethICMP, &ipL, &icmpL)
						_ = handle.WritePacketData(buf.Bytes())

						if delay > 0 {
							time.Sleep(delay)
						}
					}
				}
				time.Sleep(2 * time.Second)
			}
		}()
	}

	<-ctx.Done()

	lista := make([]*models.Dispositivo, 0, len(found))
	for _, d := range found {
		lista = append(lista, d)
	}
	sort.Slice(lista, func(i, j int) bool {
		return IpToInt(lista[i].IP) < IpToInt(lista[j].IP)
	})
	return lista
}

func getPcapInterfaceName(iface *net.Interface) (string, error) {
	if runtime.GOOS != "windows" {
		return iface.Name, nil
	}

	// No Windows, precisa encontrar o nome do dispositivo pcap que corresponde ao IP da interface Go
	meuIP := ObterMeuIP(iface)
	if meuIP == nil {
		return iface.Name, nil // Fallback
	}

	devs, err := pcap.FindAllDevs()
	if err != nil {
		return iface.Name, nil
	}

	for _, dev := range devs {
		for _, addr := range dev.Addresses {
			if addr.IP != nil && addr.IP.Equal(meuIP) {
				return dev.Name, nil // ex: \Device\NPF_{GUID}
			}
		}
	}
	return iface.Name, nil
}
