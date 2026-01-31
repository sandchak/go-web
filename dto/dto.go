package dto

type CountrySummary struct {
	Name           string
	ISOCode        string
	CountryFlagURL string
}

type CountryDetails struct {
	Name            string
	ISOCode         string
	CountryFlagURL  string
	CapitalCity     string
	ISOPhoneCode    string
	MainLang        string
	ContinentCode   string
	CurrencyISOCode string
	GeoCode         GeoCode
}

type GeoCode struct {
	Lat float64
	Lng float64
}
