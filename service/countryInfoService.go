package service

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"g-soap/dto"
	"g-soap/service/model"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/patrickmn/go-cache"
)

type CountryInfoService interface {
	FullCountryInfo(countryISOCode string) (*dto.CountryDetails, error)
	ListOfCountryNamesByCode() (*model.ListOfCountryNamesByCodeResult, error)
}

type countryInfoService struct {
	URL    string
	Client *http.Client
	Store  *cache.Cache
}

func NewCountryServiceInfo(URL string) CountryInfoService {
	return &countryInfoService{
		URL:    URL,
		Client: &http.Client{},
		Store:  cache.New(24*time.Hour, 1*time.Hour),
	}
}

var geoCodeServiceImpl GeoCodeService

func (cis *countryInfoService) FullCountryInfo(countryISOCode string) (*dto.CountryDetails, error) {

	if cachedData, found := cis.Store.Get(countryISOCode); found {
		fmt.Printf("Found the '%s' country info in cache\n", countryISOCode)
		return cachedData.(*dto.CountryDetails), nil
	}
	geoCodeServiceURL := os.Getenv("OPENCAGEDATA_URL")
	geoCodeServiceApiKey := os.Getenv("OPENCAGEDATA_API_KEK")
	geoCodeServiceImpl = NewGeoCodeService(geoCodeServiceURL, geoCodeServiceApiKey)
	fmt.Println("Calling API to get the full country info for countryCode : ", countryISOCode)
	fullCountryInfoRequest := model.FullCountryInfoReqEnvelope{
		Body: model.FullCountryInfoReqBody{
			FullCountryInfo: model.FullCountryInfo{
				CountryISOCode: countryISOCode,
			},
		},
	}

	reqBytes, err := xml.Marshal(fullCountryInfoRequest)
	if err != nil {
		fmt.Println("Error marshalling request")
		return nil, err
	}
	//fmt.Println(string(reqBytes))

	request, err := http.NewRequest(http.MethodPost, cis.URL, bytes.NewBuffer(reqBytes))
	if err != nil {
		fmt.Println("Error creating request")
		return nil, err
	}

	request.Header.Set("Content-Type", "text/xml; charset=utf-8")

	resp, err := cis.Client.Do(request)
	if err != nil {
		fmt.Println(err.Error())
		return nil, err

	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Error ", err)
		return nil, err
	}
	//fmt.Println(string(respBytes))

	var responseEnvelope *model.FullCountryInfoResEnvelope
	if err = xml.Unmarshal(respBytes, &responseEnvelope); err != nil {
		fmt.Println("Error ", err)
		return nil, err
	}

	if len(responseEnvelope.Body.FullCountryInfoResponse.FullCountryInfoResult) > 0 {
		countryName := responseEnvelope.Body.FullCountryInfoResponse.FullCountryInfoResult[0].Name
		capitalCity := responseEnvelope.Body.FullCountryInfoResponse.FullCountryInfoResult[0].CapitalCity
		geoCodeInfo, err := geoCodeServiceImpl.GetGeoCodeDataByCityName(fmt.Sprintf("%s,%s", capitalCity, countryName))
		if err != nil && err.Error() != "Not Found" {
			log.Fatal("Error : ", err)
		}
		//fmt.Println(geoCodeInfo)
		var lang string
		if len(responseEnvelope.Body.FullCountryInfoResponse.FullCountryInfoResult[0].Languages.Language) > 0 {
			lang = responseEnvelope.Body.FullCountryInfoResponse.FullCountryInfoResult[0].Languages.Language[0].Name
		}
		countryDetails := &dto.CountryDetails{
			Name:            countryName,
			ISOCode:         responseEnvelope.Body.FullCountryInfoResponse.FullCountryInfoResult[0].CurrencyISOCode,
			CountryFlagURL:  responseEnvelope.Body.FullCountryInfoResponse.FullCountryInfoResult[0].CountryFlag,
			CapitalCity:     capitalCity,
			ISOPhoneCode:    responseEnvelope.Body.FullCountryInfoResponse.FullCountryInfoResult[0].PhoneCode,
			MainLang:        lang,
			ContinentCode:   responseEnvelope.Body.FullCountryInfoResponse.FullCountryInfoResult[0].ContinentCode,
			CurrencyISOCode: responseEnvelope.Body.FullCountryInfoResponse.FullCountryInfoResult[0].CurrencyISOCode,
			GeoCode: dto.GeoCode{
				Lat: geoCodeInfo.Latitude,
				Lng: geoCodeInfo.Longitude,
			},
		}
		//fmt.Println(countryDetails)
		//Store the countryInfo in cache
		cis.Store.Set(countryISOCode, countryDetails, cache.DefaultExpiration)
		return countryDetails, nil
	}

	return nil, errors.New("Not Found")
}

func (cis *countryInfoService) ListOfCountryNamesByCode() (*model.ListOfCountryNamesByCodeResult, error) {

	//Cache Store key for country list
	countryList := "countryList"
	if cachedData, found := cis.Store.Get(countryList); found {
		fmt.Println("Found countryList data in cache")
		return cachedData.(*model.ListOfCountryNamesByCodeResult), nil
	}
	fmt.Println("Calling API for countryList")
	ListOfCountryNamesByCodeReq := model.ListOfCountryNamesByCodeReqEnvelope{
		Body: model.ListOfCountryNamesByCodeReqBody{
			ListOfCountryNamesByCode: struct{}{},
		},
	}
	reqByte, err := xml.Marshal(ListOfCountryNamesByCodeReq)
	fmt.Println(string(reqByte))
	if err != nil {
		fmt.Println("Error : ", err)
		return nil, err
	}
	request, err := http.NewRequest(http.MethodPost, cis.URL, bytes.NewBuffer(reqByte))
	if err != nil {
		fmt.Println("Error :", err)
		return nil, err
	}
	request.Header.Set("Content-Type", "text/xml; charset=utf-8")

	resp, err := cis.Client.Do(request)
	if err != nil {
		fmt.Println("Error :", err)
		return nil, err
	}

	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Error ", err)
		return nil, err
	}
	//fmt.Println(string(respBytes))

	var responseEnvelope *model.ListOfCountryNamesByCodeResEnvelope
	if err = xml.Unmarshal(respBytes, &responseEnvelope); err != nil {
		fmt.Println("Error ", err)
		return nil, err
	}
	cis.Store.Set(countryList, &responseEnvelope.Body.ListOfCountryNamesByCodeResponse.ListOfCountryNamesByCodeResult, cache.DefaultExpiration)
	return &responseEnvelope.Body.ListOfCountryNamesByCodeResponse.ListOfCountryNamesByCodeResult, nil

}
