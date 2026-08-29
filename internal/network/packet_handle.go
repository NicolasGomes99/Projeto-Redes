package network

import (
	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"
)

type PacketHandle interface {
	WritePacketData(data []byte) error
	ReadPacketData() (data []byte, ci gopacket.CaptureInfo, err error)
	LinkType() layers.LinkType
}
