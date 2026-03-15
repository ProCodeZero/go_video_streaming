package api

import (
	"encoding/json"
	"log"
	"net/http"
)

func (apiCfg *ApiConfig) ResponseWithError(w http.ResponseWriter, code int, msg string) {
	message := map[string]string{"error": msg}
	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("Error marchalling json: %s", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(data)
}

func (apiCfg *ApiConfig) ResponseWithJSON(w http.ResponseWriter, code int, payload any) {
	data, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Error marchalling json: %s", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(data)
}
