package model

import "encoding/xml"

type FullCountryInfoReqEnvelope struct {
	XMLName xml.Name               `xml:"http://schemas.xmlsoap.org/soap/envelope/ Envelope"`
	Body    FullCountryInfoReqBody `xml:"http://schemas.xmlsoap.org/soap/envelope/ Body"`
}

type FullCountryInfoReqBody struct {
	FullCountryInfo FullCountryInfo `xml:"http://www.oorsprong.org/websamples.countryinfo FullCountryInfo"`
}

type FullCountryInfo struct {
	CountryISOCode string `xml:"http://www.oorsprong.org/websamples.countryinfo sCountryISOCode"`
}

type FullCountryInfoResEnvelope struct {
	XMLName xml.Name               `xml:"http://schemas.xmlsoap.org/soap/envelope/ Envelope"`
	Body    FullCountryInfoResBody `xml:"http://schemas.xmlsoap.org/soap/envelope/ Body"`
}

type FullCountryInfoResBody struct {
	FullCountryInfoResponse FullCountryInfoResponse `xml:"http://www.oorsprong.org/websamples.countryinfo FullCountryInfoResponse"`
}

type FullCountryInfoResponse struct {
	FullCountryInfoResult []FullCountryInfoResult `xml:"http://www.oorsprong.org/websamples.countryinfo FullCountryInfoResult"`
}

type FullCountryInfoResult struct {
	ISOCode         string    `xml:"http://www.oorsprong.org/websamples.countryinfo sISOCode"`
	Name            string    `xml:"http://www.oorsprong.org/websamples.countryinfo sName"`
	CapitalCity     string    `xml:"http://www.oorsprong.org/websamples.countryinfo sCapitalCity"`
	PhoneCode       string    `xml:"http://www.oorsprong.org/websamples.countryinfo sPhoneCode"`
	ContinentCode   string    `xml:"http://www.oorsprong.org/websamples.countryinfo sContinentCode"`
	CurrencyISOCode string    `xml:"http://www.oorsprong.org/websamples.countryinfo sCurrencyISOCode"`
	CountryFlag     string    `xml:"http://www.oorsprong.org/websamples.countryinfo sCountryFlag"`
	Languages       Languages `xml:"http://www.oorsprong.org/websamples.countryinfo Languages"`
}

type Languages struct {
	Language []Language `xml:"http://www.oorsprong.org/websamples.countryinfo tLanguage"`
}

type Language struct {
	ISOCode string `xml:"http://www.oorsprong.org/websamples.countryinfo sISOCode"`
	Name    string `xml:"http://www.oorsprong.org/websamples.countryinfo sName"`
}

type ListOfCountryNamesByCodeReqEnvelope struct {
	XMLName xml.Name                        `xml:"http://schemas.xmlsoap.org/soap/envelope/ Envelope"`
	Body    ListOfCountryNamesByCodeReqBody `xml:"http://schemas.xmlsoap.org/soap/envelope/ Body"`
}

type ListOfCountryNamesByCodeReqBody struct {
	ListOfCountryNamesByCode any `xml:"http://www.oorsprong.org/websamples.countryinfo ListOfCountryNamesByCode"`
}

type ListOfCountryNamesByCodeResEnvelope struct {
	XMLName xml.Name                        `xml:"http://schemas.xmlsoap.org/soap/envelope/ Envelope"`
	Body    ListOfCountryNamesByCodeResBody `xml:"http://schemas.xmlsoap.org/soap/envelope/ Body"`
}

type ListOfCountryNamesByCodeResBody struct {
	ListOfCountryNamesByCodeResponse ListOfCountryNamesByCodeResponse `xml:"http://www.oorsprong.org/websamples.countryinfo ListOfCountryNamesByCodeResponse"`
}

type ListOfCountryNamesByCodeResponse struct {
	ListOfCountryNamesByCodeResult ListOfCountryNamesByCodeResult `xml:"http://www.oorsprong.org/websamples.countryinfo ListOfCountryNamesByCodeResult"`
}

type ListOfCountryNamesByCodeResult struct {
	CountryCodeAndName []CountryCodeAndName `xml:"http://www.oorsprong.org/websamples.countryinfo tCountryCodeAndName"`
}

type CountryCodeAndName struct {
	ISOCode string `xml:"http://www.oorsprong.org/websamples.countryinfo sISOCode"`
	Name    string `xml:"http://www.oorsprong.org/websamples.countryinfo sName"`
}

type GeoCode struct {
	Latitude  float64
	Longitude float64
}
