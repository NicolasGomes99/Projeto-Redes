package models

type Dispositivo struct {
	IP            string   `json:"ip"`
	MAC           string   `json:"mac"`
	Vendor        string   `json:"vendor"`
	Hostname      string   `json:"hostname"`
	OSFingerprint string   `json:"os_fingerprint"`
	InfoExtra     []string `json:"info_extra"`
	Portas        []int    `json:"portas_abertas"`
}
