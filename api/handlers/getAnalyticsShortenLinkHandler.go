package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"shortener/bl/queries"
)

type GetAnalyticsShortenLinkHandlerDto struct {
	Link string
}

func GetAnalyticsShortenLinkHandler(writer http.ResponseWriter, request *http.Request) {
	log.Println("Get analytics shorten link handler")
	if request.Method != http.MethodGet {
		http.Error(writer, "Method is not supported", http.StatusMethodNotAllowed)
		return
	}

	link := request.PathValue("link")

	handler := commands.NewGetAnalyticsShortenQueriesHandler()
	resultPtr, err := handler.GetAnalyticsShorten(commands.GetAnalyticsShortenQuery{
		ShortLink: link,
	})
	if err != nil {
		returnError(err, writer)
		return
	}

	clicks := (*resultPtr).Clicks
	jsonBytes, err := json.Marshal(clicks)
	if err != nil {
		returnError(err, writer)
		return
	}
	writer.Write(jsonBytes)

	writer.Header().Set("Content-Type", "application/json")
}
