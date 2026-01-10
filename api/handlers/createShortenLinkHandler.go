package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"shortener/bl/commands"
)

type CreateShortenLinkDto struct {
	Link string
}

func CreateShortenLinkHandler(writer http.ResponseWriter, request *http.Request) {
	log.Println("Create shorten link handler")

	if request.Method != http.MethodPost {
		http.Error(writer, "Method is not supported", http.StatusMethodNotAllowed)
		return
	}

	var dto CreateShortenLinkDto

	decoder := json.NewDecoder(request.Body)
	err := decoder.Decode(&dto)
	if err != nil {
		http.Error(writer, "Invalid JSON", http.StatusBadRequest)
		fmt.Printf("Error decoding JSON: %v\n", err)
		return
	}

	handler := commands.NewCreateShortenLinkCommandHandler()

	result, err := handler.CreateShortenLink(commands.CreateShortenLinkCommand(dto))
	if err != nil {
		returnError(err, writer)
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusCreated)
	fmt.Fprint(writer, SuccessDto{Result: result})
}
