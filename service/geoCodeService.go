package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"g-soap/service/model"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/patrickmn/go-cache"
)

type GeoCodeService interface {
	GetGeoCodeDataByCityName(cityName string) (*model.GeoCode, error)
}

type geoCodeService struct {
	URL    string
	ApiKey string
	Client *http.Client
	Store  *cache.Cache
}

func NewGeoCodeService(url string, apiKey string) GeoCodeService {
	return &geoCodeService{
		URL:    url,
		ApiKey: apiKey,
		Client: &http.Client{},
		Store:  cache.New(24*time.Hour, 1*time.Hour),
	}
}

func (gcs *geoCodeService) GetGeoCodeDataByCityName(cityName string) (*model.GeoCode, error) {

	if cachedData, found := gcs.Store.Get(cityName); found {
		fmt.Printf("Found GeoCode for '%s' in cache\n", cityName)
		return cachedData.(*model.GeoCode), nil
	}
	fmt.Printf("Calling API to get the GeoCode data for : '%s'\n", cityName)
	parsedResponse := make(map[string]any)

	url, _ := url.Parse(gcs.URL)
	q := url.Query()
	q.Set("q", cityName)
	q.Set("key", gcs.ApiKey)
	url.RawQuery = q.Encode()

	request, err := http.NewRequest(http.MethodGet, url.String(), nil)
	if err != nil {
		fmt.Println("Error : ", err)
		return nil, err
	}
	request.URL.Query()

	response, err := gcs.Client.Do(request)
	if err != nil {
		fmt.Println("Error : ", err)
		return nil, err
	}

	defer response.Body.Close()

	responseBytes, err := io.ReadAll(response.Body)
	if err != nil {
		fmt.Println("Error ", err)
		return nil, err
	}
	//fmt.Println(string(responseBytes))
	if err := json.Unmarshal(responseBytes, &parsedResponse); err != nil {
		fmt.Println("Error ", err)
		return nil, err
	}
	var gc *model.GeoCode
	results, ok := parsedResponse["results"].([]any)

	if ok && len(results) > 0 {
		//fmt.Println(results)
		result0, ok := results[0].(map[string]any)
		if ok {
			//fmt.Println(result0)
			geometry, ok := result0["geometry"].(map[string]any)
			if ok {
				//fmt.Println(geometry)
				lat := geometry["lat"].(float64)
				lng := geometry["lng"].(float64)
				gc = &model.GeoCode{
					Latitude:  lat,
					Longitude: lng,
				}
				//fmt.Println(gc)
				gcs.Store.Set(cityName, gc, cache.DefaultExpiration)
				return gc, nil
			}

		}
	}

	return &model.GeoCode{}, errors.New("Not Found")

}
