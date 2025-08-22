package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/Anurag123Chauhan/goPractice/internal/validator"
)

func (app *application) internalServerError(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("Internal server error: %s path: %s error: %s", r.Method, r.URL.Path, err.Error())
	writeJSONError(w, http.StatusInternalServerError, "Server encountered a problem")
}

func (app *application) badRequestResponse(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("Bad Request error: %s path: %s error: %s", r.Method, r.URL.Path, err.Error())
	writeJSONError(w, http.StatusBadRequest, err.Error())
}

func (app *application) notFoundResponse(w http.ResponseWriter, r *http.Request) {
	log.Printf("Not Found error: %s path: %s", r.Method, r.URL.Path)
	writeJSONError(w, http.StatusNotFound, "Resource not found")
}

func (app *application) validationResponse(w http.ResponseWriter, r *http.Request, v *validator.Validator) {
	log.Printf("Validation error: %s path: %s", r.Method, r.URL.Path)
	// Need to convert map to json to pass to writeJSONError
	data, err := json.Marshal(v.Error)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}
	writeJSONError(w, http.StatusUnprocessableEntity, string(data))
}