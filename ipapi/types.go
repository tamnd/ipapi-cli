package ipapi

// IPInfo holds geolocation data for an IP address.
type IPInfo struct {
	Query       string  `json:"query"        kit:"id"`
	Status      string  `json:"status"`
	Country     string  `json:"country"`
	CountryCode string  `json:"country_code"`
	RegionName  string  `json:"region_name"`
	City        string  `json:"city"`
	Zip         string  `json:"zip"`
	Lat         float64 `json:"lat"`
	Lon         float64 `json:"lon"`
	Timezone    string  `json:"timezone"`
	ISP         string  `json:"isp"`
	Org         string  `json:"org"`
	AS          string  `json:"as"`
}

// unexported wire type -- only used inside ipapi.go for JSON decode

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
		Query:       raw.Query,
		Status:      raw.Status,
		Country:     raw.Country,
		CountryCode: raw.CountryCode,
		RegionName:  raw.RegionName,
		City:        raw.City,
		Zip:         raw.Zip,
		Lat:         raw.Lat,
		Lon:         raw.Lon,
		Timezone:    raw.Timezone,
		ISP:         raw.ISP,
		Org:         raw.Org,
		AS:          raw.As,
	}
}
