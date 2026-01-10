package api

import (
	"fmt"
	"net/http"
	"shortener/api/handlers"
)

func InitRoutes() {
	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/shorten", handlers.CreateShortenLinkHandler)
	http.HandleFunc("/s/{link}", handlers.UseShortenLinkHandler)
	http.HandleFunc("/analytics/{link}", handlers.GetAnalyticsShortenLinkHandler)
}

func indexHandler(writer http.ResponseWriter, request *http.Request) {
	_, err := writer.Write([]byte("Shorten application"))
	if err != nil {
		fmt.Println(err)
	}
}
