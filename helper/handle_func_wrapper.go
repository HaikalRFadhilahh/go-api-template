package helper

import (
	"net/http"
)

type f func(w http.ResponseWriter, r *http.Request) error

func HandleFuncWrapper(f f) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		err := f(w, r)

		if err != nil {
			ReturnErrorResponse(w, err)
		}
	}
}
