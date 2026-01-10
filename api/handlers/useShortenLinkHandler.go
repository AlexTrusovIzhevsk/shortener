package handlers

import (
	"io"
	"log"
	"net/http"
	"shortener/bl/commands"
)

func UseShortenLinkHandler(writer http.ResponseWriter, request *http.Request) {
	log.Println("Use shorten link handler")

	if request.Method != http.MethodGet {
		http.Error(writer, "Method is not supported", http.StatusMethodNotAllowed)
		return
	}

	link := request.PathValue("link")

	handler := commands.NewUseShortenLinkCommandHandler()

	originalLink, err := handler.UseShortenLink(commands.UseShortenLinkCommand{
		ShortLink: link,
		IpAddress: request.RemoteAddr,
		UserAgent: request.Header.Get("User-Agent"),
	})
	if err != nil {
		returnError(err, writer)
		return
	}

	proxyRequest, err := http.NewRequest("GET", originalLink, request.Body)
	if err != nil {
		http.Error(writer, "Failed to create proxy request", http.StatusInternalServerError)
		return
	}

	for key, values := range request.Header {
		for _, value := range values {
			proxyRequest.Header.Add(key, value)
		}
	}

	client := &http.Client{}
	response, err := client.Do(proxyRequest)
	if err != nil {
		http.Error(writer, "Failed to reach upstream server", http.StatusBadGateway)
		return
	}
	defer response.Body.Close()

	writer.WriteHeader(response.StatusCode)
	for key, values := range response.Header {
		for _, value := range values {
			writer.Header().Add(key, value)
		}
	}

	_, err = io.Copy(writer, response.Body)
	if err != nil {
		log.Printf("Failed to write response: %v", err)
		return
	}
}
