package helper

import (
	"encoding/json"
	"net/http"

	"github.com/charmbracelet/log"
)

type SuccessResponse[T any] struct {
	StatusCode int    `json:"statusCode"`
	Status     string `json:"status"`
	Message    string `json:"message"`
	Data       T      `json:"data"`
}

func ReturnSuccessResponse[T any](w http.ResponseWriter, sr SuccessResponse[T]) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(sr.StatusCode)
	err := json.NewEncoder(w).Encode(sr)
	if err != nil {
		log.Error(err.Error())
		return err
	}

	return nil
}
