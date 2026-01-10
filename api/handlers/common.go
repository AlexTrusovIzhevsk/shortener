package handlers

import (
	"encoding/json"
	"net/http"
)

type SuccessDto struct {
	Result string
}

type ErrorDto struct {
	Error string
}

func returnError(err error, writer http.ResponseWriter) {
	errorDto := ErrorDto{Error: err.Error()}
	jsonBytes, _ := json.Marshal(errorDto)
	errorBody := string(jsonBytes)
	http.Error(writer, errorBody, http.StatusInternalServerError)
}
