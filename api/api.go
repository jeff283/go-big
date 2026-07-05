package api

import (
	"encoding/json"
	"net/http"
)

// TYPES

type CoinBalanceParams struct {
	Username string
}

type CoinBalanceResponse struct {
	Code    int
	Balance int64
}

type Error struct {
	Code    int
	Message string
}

// write error helper
func writeError(writer http.ResponseWriter, message string, code int) {
	resp := Error{
		Code:    code,
		Message: message,
	}

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(code)

	json.NewEncoder(writer).Encode(resp)

}

var (
	// ext error
	RequestErrorHandler = func(w http.ResponseWriter, err error) {
		writeError(w, err.Error(), http.StatusBadRequest)

	}
	// internal errors
	InternalErrorHanlder = func(w http.ResponseWriter) {
		writeError(w, "An Expected Error Occured", http.StatusInternalServerError)

	}
)
