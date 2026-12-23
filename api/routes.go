package api

import (
	"encoding/json"
	"errors"
	"fakebr/internal"
	"io"
	"log"
	"net/http"
)

type R map[string]any

func getCPF(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type", "application/json")
	cpf := internal.GerarCPF()
	json.NewEncoder(w).Encode(R{
		"cpf": cpf,
	})
}

func getCNPJ(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type", "application/json")
	var config internal.CNPJConfig
	if err := json.NewDecoder(r.Body).Decode(&config); err != nil && !errors.Is(err, io.EOF) {
		http.Error(w, err.Error(), http.StatusBadRequest)
        return
	}

	cnpj := internal.GerarCNPJ(config)
	json.NewEncoder(w).Encode(R{
		"cnpj": cnpj,
	})
}

type ieConfig struct {
	Uf string
}

func getIE(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type", "application/json")
	var ieConfig ieConfig
	if err := json.NewDecoder(r.Body).Decode(&ieConfig); err != nil && !errors.Is(err, io.EOF){
		http.Error(w, err.Error(), http.StatusBadRequest)
        return
	}

	ie := internal.GerarIE(ieConfig.Uf)
	json.NewEncoder(w).Encode(R{
		"ie": ie,
	})
}

func RunServer() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /cpf", getCPF)
	mux.HandleFunc("POST /cpf", getCPF)

	mux.HandleFunc("POST /cnpj", getCNPJ)

	mux.HandleFunc("POST /ie", getIE)

	log.Println("Server running on :8080")
	http.ListenAndServe(":8080", mux)
}