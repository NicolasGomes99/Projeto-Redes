package enricher

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/xml"
	"fmt"
	"io"
	"net"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/miekg/dns"
	"github.com/nettojulio/argos-net-mapper/internal/models"
)

const SERVICE_TIMEOUT = 2500 * time.Millisecond

var dialSemaphore = make(chan struct{}, 100)

type UPnPDevice struct {
	FriendlyName string `xml:"device>friendlyName"`
	ModelName    string `xml:"device>modelName"`
}

func EnrichAll(ctx context.Context, dispositivos []*models.Dispositivo) {
	var wg sync.WaitGroup
	sem := make(chan struct{}, 40)

EnrichLoop:
	for _, d := range dispositivos {
		select {
		case <-ctx.Done():
			break EnrichLoop
		default:
		}

		wg.Add(1)
		go func(dev *models.Dispositivo) {
			defer wg.Done()
			select {
			case <-ctx.Done():
				// Aborta se foi cancelado antes de adquirir o semáforo
				return
			case sem <- struct{}{}:
			}

			enrichDevice(dev)
			<-sem
		}(d)
	}
	wg.Wait()
}

func enrichDevice(d *models.Dispositivo) {
	originalHostname := d.Hostname

	var wgE sync.WaitGroup
	cHost := make(chan string, 1)
	cMDNS := make(chan string, 1)
	cNB := make(chan string, 1)
	cUPnP := make(chan string, 1)
	cWeb := make(chan string, 1)

	wgE.Add(5)
	go func() { defer wgE.Done(); cHost <- lookupDNS(d.IP) }()
	go func() { defer wgE.Done(); cMDNS <- queryMDNS(d.IP) }()
	go func() { defer wgE.Done(); cNB <- queryNetBIOS(d.IP) }()
	go func() { defer wgE.Done(); cUPnP <- queryUPnP(d.IP) }()
	go func() { defer wgE.Done(); cWeb <- getHTTPTitle(d.IP) }()

	// Port Scan Multi-Threaded (Principais Portas TCP)
	var mu sync.Mutex
	commonPorts := []int{21, 22, 23, 25, 53, 80, 110, 111, 135, 139, 443, 445, 548, 631, 993, 995, 1433, 1521, 3306, 3389, 5432, 5900, 8080, 8443, 9100}

	for _, p := range commonPorts {
		wgE.Add(1)
		go func(port int) {
			defer wgE.Done()
			if checkPort(d.IP, port) {
				mu.Lock()
				d.Portas = append(d.Portas, port)
				mu.Unlock()
			}
		}(p)
	}

	wgE.Wait()
	close(cHost)
	close(cMDNS)
	close(cNB)
	close(cUPnP)
	close(cWeb)

	sort.Ints(d.Portas)

	// Consolidar Hostnames

	dnsN, mdnsN, nbN, upnpN, webN := <-cHost, <-cMDNS, <-cNB, <-cUPnP, <-cWeb

	if mdnsN != "" {
		d.InfoExtra = append(d.InfoExtra, "mDNS:"+mdnsN)
	}
	if nbN != "" {
		d.InfoExtra = append(d.InfoExtra, "NB:"+nbN)
	}
	if upnpN != "" {
		d.InfoExtra = append(d.InfoExtra, "UPnP:"+upnpN)
	}
	if webN != "" {
		d.InfoExtra = append(d.InfoExtra, "Web:"+webN)
	}

	if IsUselessName(upnpN, d.MAC) {
		upnpN = ""
	}
	if IsUselessName(mdnsN, d.MAC) {
		mdnsN = ""
	}
	if IsUselessName(nbN, d.MAC) {
		nbN = ""
	}
	if IsUselessName(dnsN, d.MAC) {
		dnsN = ""
	}
	if IsUselessName(webN, d.MAC) {
		webN = ""
	}
	if IsUselessName(originalHostname, d.MAC) {
		originalHostname = ""
	}

	if upnpN != "" {
		d.Hostname = upnpN
	} else if mdnsN != "" {
		d.Hostname = mdnsN
	} else if nbN != "" {
		d.Hostname = nbN
	} else if dnsN != "" {
		d.Hostname = dnsN
	} else if webN != "" && webN != "Web Interface" {
		d.Hostname = webN
	} else if originalHostname != "" && originalHostname != "-" {
		d.Hostname = originalHostname
	} else if d.Vendor != "Desconhecido" && d.Vendor != "" {
		d.Hostname = "(" + strings.Split(d.Vendor, " ")[0] + ")"
	} else {
		d.Hostname = "-"
	}
}

func lookupDNS(ip string) string {
	names, err := net.LookupAddr(ip)
	if err == nil && len(names) > 0 {
		return strings.TrimSuffix(names[0], ".")
	}
	return ""
}

func getHTTPTitle(ip string) string {
	c := http.Client{Timeout: SERVICE_TIMEOUT, Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	r, err := c.Get("http://" + ip)
	if err == nil {
		defer func() { _ = r.Body.Close() }()
		if s := r.Header.Get("Server"); s != "" && len(s) < 20 {
			return s
		}
		b, _ := io.ReadAll(io.LimitReader(r.Body, 2048))
		h := strings.ToLower(string(b))
		if s := strings.Index(h, "<title>"); s != -1 {
			if e := strings.Index(h[s:], "</title>"); e != -1 {
				return strings.TrimSpace(string(b[s+7 : s+e]))
			}
		}
		return "Web Interface"
	}
	return ""
}

func queryUPnP(ip string) string {
	t := fmt.Sprintf("%s:1900", ip)
	c, err := net.DialTimeout("udp", t, 500*time.Millisecond)
	if err != nil {
		return ""
	}
	defer func() { _ = c.Close() }()
	_, _ = c.Write([]byte("M-SEARCH * HTTP/1.1\r\nHOST: " + t + "\r\nST: ssdp:all\r\nMAN: \"ssdp:discover\"\r\nMX: 1\r\n\r\n"))
	_ = c.SetReadDeadline(time.Now().Add(800 * time.Millisecond))
	b := make([]byte, 2048)
	n, err := c.Read(b)
	if err != nil {
		return ""
	}
	loc := ""
	for _, l := range strings.Split(string(b[:n]), "\r\n") {
		if strings.HasPrefix(strings.ToUpper(l), "LOCATION:") {
			loc = strings.TrimSpace(l[9:])
			break
		}
	}
	if loc == "" {
		return ""
	}
	cl := http.Client{Timeout: SERVICE_TIMEOUT}
	r, err := cl.Get(loc)
	if err != nil {
		return ""
	}
	defer func() { _ = r.Body.Close() }()
	bx, _ := io.ReadAll(r.Body)
	var d UPnPDevice
	_ = xml.Unmarshal(bx, &d)
	if d.FriendlyName != "" {
		return d.FriendlyName
	}
	return d.ModelName
}

func queryMDNS(ip string) string {
	a, err := dns.ReverseAddr(ip)
	if err != nil {
		return ""
	}
	cl := new(dns.Client)
	cl.Timeout = 500 * time.Millisecond
	m := new(dns.Msg)
	m.SetQuestion(a, dns.TypePTR)
	m.RecursionDesired = false
	in, _, err := cl.Exchange(m, "224.0.0.251:5353")
	if err == nil && len(in.Answer) > 0 {
		if ptr, ok := in.Answer[0].(*dns.PTR); ok {
			return strings.TrimSuffix(ptr.Ptr, ".")
		}
	}
	return ""
}

func queryNetBIOS(ip string) string {
	p := []byte{0x80, 0x94, 0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x20, 0x43, 0x4b, 0x41, 0x41, 0x41, 0x41, 0x41, 0x41, 0x41, 0x41, 0x41, 0x41, 0x41, 0x41, 0x41, 0x41, 0x41, 0x41, 0x41, 0x41, 0x41, 0x41, 0x41, 0x41, 0x41, 0x41, 0x41, 0x41, 0x00, 0x00, 0x21, 0x00, 0x01}
	c, err := net.DialTimeout("udp", ip+":137", 300*time.Millisecond)
	if err != nil {
		return ""
	}
	defer func() { _ = c.Close() }()
	_, _ = c.Write(p)
	_ = c.SetReadDeadline(time.Now().Add(300 * time.Millisecond))
	b := make([]byte, 1024)
	n, err := c.Read(b)
	if err != nil || n < 57 {
		return ""
	}
	num := int(b[56])
	off := 57
	for i := 0; i < num; i++ {
		if off+18 > n {
			break
		}
		if b[off+15] == 0x00 || b[off+15] == 0x20 {
			return string(bytes.Trim(b[off:off+15], "\x00 "))
		}
		off += 18
	}
	return ""
}

func checkPort(ip string, p int) bool {
	dialSemaphore <- struct{}{}
	defer func() { <-dialSemaphore }()

	c, err := net.DialTimeout("tcp", fmt.Sprintf("%s:%d", ip, p), 300*time.Millisecond)
	if err == nil {
		_ = c.Close()
		return true
	}
	return false
}

func IsUselessName(name string, mac string) bool {
	if name == "" || name == "-" {
		return false
	}
	cleanMac := strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(mac, ":", ""), "-", ""))
	cleanName := strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(name, ":", ""), "-", ""))
	return cleanName == cleanMac || strings.Contains(cleanName, cleanMac)
}
