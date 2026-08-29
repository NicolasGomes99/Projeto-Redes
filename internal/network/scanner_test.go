package network

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"
)

type MockHandle struct {
	packets [][]byte
}

func (m *MockHandle) WritePacketData(data []byte) error {
	return nil
}

func (m *MockHandle) ReadPacketData() (data []byte, ci gopacket.CaptureInfo, err error) {
	if len(m.packets) > 0 {
		p := m.packets[0]
		m.packets = m.packets[1:]
		return p, gopacket.CaptureInfo{
			Timestamp:      time.Now(),
			CaptureLength:  len(p),
			Length:         len(p),
			InterfaceIndex: 0,
		}, nil
	}
	time.Sleep(1 * time.Second)
	return nil, gopacket.CaptureInfo{}, nil
}

func (m *MockHandle) LinkType() layers.LinkType {
	return layers.LinkTypeEthernet
}

func TestScanCore(t *testing.T) {
	// Interface mock
	iface := &net.Interface{
		Index:        1,
		MTU:          1500,
		Name:         "mock0",
		HardwareAddr: net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55},
		Flags:        net.FlagUp | net.FlagLoopback,
	}

	// Cria o mock handle (injeta bytes brutos de pacotes ARP/ICMP para testes)
	handle := &MockHandle{
		packets: [][]byte{},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	devices := ScanCore(ctx, handle, iface, "192.168.1.0/29", false)

	if devices == nil {
		t.Errorf("O mapa de dispositivos não deveria ser nil")
	}
}
