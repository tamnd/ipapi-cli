package ipapi

import "fmt"

// IPInfo holds geolocation data for an IP address.
type IPInfo struct {
	IP          string `kit:"id" json:"ip"`
	Country     string `json:"country"`
	CountryCode string `json:"country_code"`
	Region      string `json:"region"`
	City        string `json:"city"`
	ZIP         string `json:"zip"`
	Lat         string `json:"lat"`
	Lon         string `json:"lon"`
	Timezone    string `json:"timezone"`
	ISP         string `json:"isp"`
	Org         string `json:"org"`
	AS          string `json:"as"`
}

// unexported wire type — only used inside ipapi.go for JSON decode

type rawIPInfo struct {
	Status      string  `json:"status"`
	Country     string  `json:"country"`
	CountryCode string  `json:"countryCode"`
	Region      string  `json:"region"`
	RegionName  string  `json:"regionName"`
	City        string  `json:"city"`
	Zip         string  `json:"zip"`
	Lat         float64 `json:"lat"`
	Lon         float64 `json:"lon"`
	Timezone    string  `json:"timezone"`
	ISP         string  `json:"isp"`
	Org         string  `json:"org"`
	As          string  `json:"as"`
	Query       string  `json:"query"`
	Message     string  `json:"message"`
}

func rawToIPInfo(raw rawIPInfo) IPInfo {
	return IPInfo{
		IP:          raw.Query,
		Country:     raw.Country,
		CountryCode: raw.CountryCode,
		Region:      raw.Region,
		City:        raw.City,
		ZIP:         raw.Zip,
		Lat:         fmt.Sprintf("%.4f", raw.Lat),
		Lon:         fmt.Sprintf("%.4f", raw.Lon),
		Timezone:    raw.Timezone,
		ISP:         raw.ISP,
		Org:         raw.Org,
		AS:          raw.As,
	}
}
