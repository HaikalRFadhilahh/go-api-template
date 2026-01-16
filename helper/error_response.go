package helper

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/charmbracelet/log"
	"github.com/haikalrfadhilahh/go-api-template/internal/apperror"
)

type HttpError struct {
	StatusCode int    `json:"statusCode"`
	Status     string `json:"status"`
	Message    string `json:"message"`
}

func (he *HttpError) Error() string {
	return "HTTP Error"
}

func ReturnErrorResponse(w http.ResponseWriter, e error) {
	var httpError *HttpError
	returnError := &HttpError{
		Status: "error",
	}

	if errors.As(e, &httpError) {
		returnError.Message = httpError.Message
		returnError.StatusCode = httpError.StatusCode
	} else if errors.Is(e, apperror.ErrNotFound) {
		returnError.Message = "Data Not Found!"
		returnError.StatusCode = http.StatusNotFound
	} else if errors.Is(e, apperror.ErrBadRequest) {
		returnError.Message = "Invalid Request Data"
		returnError.StatusCode = http.StatusBadRequest
	} else if errors.Is(e, apperror.ErrForbidden) {
		returnError.Message = "Request Denied, Don't Have Access to This Resource"
		returnError.StatusCode = http.StatusForbidden
	} else if errors.Is(e, apperror.ErrUnauthorize) {
		returnError.Message = "Request Unauthorize"
		returnError.StatusCode = http.StatusUnauthorized
	} else {
		returnError.Message = "Internal Status Error"
		returnError.StatusCode = http.StatusInternalServerError
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(returnError.StatusCode)
	if err := json.NewEncoder(w).Encode(returnError); err != nil {
		log.Error(err.Error())
	}
}
