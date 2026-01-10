package main

import (
	"fmt"
	"log"
	"net/http"
	"shortener/api"
)

func main() {
	api.InitRoutes()

	port := "8080"
	portString := ":" + string(port)

	log.Println("Сервер запущен на порту " + portString)

	err := http.ListenAndServe(portString, nil)
	if err != nil {
		fmt.Println("Ошибка запуска сервера:", err)
	}
}
