package main

import (
	"fmt"
	"g-soap/dto"
	"g-soap/service"
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/joho/godotenv"
)

var tpl *template.Template
var countrySummaryList []dto.CountrySummary
var countryInfoService service.CountryInfoService

func init() {
	_ = godotenv.Load()
	countryInfoServiceURL := os.Getenv("COUNTRYINFOSERVICE_URL")
	countryInfoService = service.NewCountryServiceInfo(countryInfoServiceURL)
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()
	fs := http.FileServer(http.Dir("./static"))
	// 2. Use StripPrefix so Go looks for "static/css/style.css"
	// inside the folder "static" as "css/style.css"
	mux.Handle("GET /static/", http.StripPrefix("/static/", fs))
	mux.HandleFunc("GET /", homePage)
	mux.HandleFunc("GET /countries/{countryISOCode}", detailsPage)

	server := http.Server{
		Addr:         fmt.Sprintf(":%s", port),
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 20 * time.Second,
	}

	listOfCountryCodes, err := countryInfoService.ListOfCountryNamesByCode()
	if err != nil {
		fmt.Println("Error : ", err)
	}

	for _, c := range listOfCountryCodes.CountryCodeAndName {
		fullCountryInfo, err := countryInfoService.FullCountryInfo(c.ISOCode)
		if err != nil {
			log.Fatal(err)
		}
		//Temporary to download images
		// path, err := utils.DownloadImageAutoName(fullCountryInfo.CountryFlagURL)
		// if err != nil {
		// 	log.Fatal("Error ", err)
		// }
		flagImgName := filepath.Base(fullCountryInfo.CountryFlagURL)

		countrySummary := &dto.CountrySummary{
			Name:           c.Name,
			ISOCode:        c.ISOCode,
			CountryFlagURL: fmt.Sprintf("/static/images/%s", flagImgName),
		}
		countrySummaryList = append(countrySummaryList, *countrySummary)
	}

	fmt.Println("Starting HTTP server on port :", port)
	log.Fatal(server.ListenAndServe())

}

func homePage(w http.ResponseWriter, r *http.Request) {
	tpl, err := tpl.ParseGlob("views/*.html")
	if err != nil {
		log.Fatal(err)
	}

	if err := tpl.ExecuteTemplate(w, "index.html", countrySummaryList); err != nil {
		log.Fatal(err)
	}
}

func detailsPage(w http.ResponseWriter, r *http.Request) {
	countryISoCode := r.PathValue("countryISOCode")
	if countryISoCode == "" {
		log.Fatal("Blank CountryISOCode")
	}

	tpl, err := tpl.ParseGlob("views/*.html")
	if err != nil {
		log.Fatal(err)
	}

	fullCountryInfo, err := countryInfoService.FullCountryInfo(countryISoCode)
	if err != nil {
		log.Fatal("Error : ", err)
	}

	fmt.Println(fullCountryInfo)
	flagImgName := filepath.Base(fullCountryInfo.CountryFlagURL)
	fullCountryInfo.CountryFlagURL = fmt.Sprintf("/static/images/%s", flagImgName)
	tpl.ExecuteTemplate(w, "CountryInfo", fullCountryInfo)

}
