package api

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"fakebr/internal"
	"io"
	"log"
	"net/http"
	"slices"
	"strings"
)

type R map[string]any

func (r R) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	if start.Name.Local == "R" {
		start.Name.Local = "response"
	}

	if err := e.EncodeToken(start); err != nil {
		return err
	}

	keys := make([]string, 0, len(r))
	for k := range r {
		keys = append(keys, k)
	}
	slices.Sort(keys)

	for k, v := range r {
		el := xml.StartElement{Name: xml.Name{Local: k}}
		if err := e.EncodeElement(v, el); err != nil {
			return err
		}
	}

	return e.EncodeToken(start.End())
}

func response(w http.ResponseWriter, r *http.Request, data R) {
	format := r.URL.Query().Get("format")

	switch format {
	case "json", "":
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(data); err != nil {
			log.Println(err)
		}
	case "xml":
		w.Header().Set("Content-Type", "application/xml")
		if err := xml.NewEncoder(w).Encode(data); err != nil {
			log.Println(err)
		}
	default:
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(data); err != nil {
			log.Println(err)
		}
	}
}

func getCPF(w http.ResponseWriter, r *http.Request) {
	cpf := internal.GerarCPF()
	response(w, r, R{"cpf": cpf})
}

func getCNPJ(w http.ResponseWriter, r *http.Request) {
	var config internal.CNPJConfig
	if err := json.NewDecoder(r.Body).Decode(&config); err != nil && !errors.Is(err, io.EOF) {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	cnpj := internal.GerarCNPJ(config)
	response(w, r, R{"cnpj": cnpj})
}

type ieConfig struct {
	Uf string
}

func getIE(w http.ResponseWriter, r *http.Request) {
	var ieConfig ieConfig
	if err := json.NewDecoder(r.Body).Decode(&ieConfig); err != nil && !errors.Is(err, io.EOF) {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if ieConfig.Uf == "" {
		ieConfig.Uf = "SP"
	}

	uf := strings.ToUpper(strings.TrimSpace(ieConfig.Uf))
	if !internal.UFSuportada(uf) {
		http.Error(w, "uf invalida: "+ieConfig.Uf, http.StatusBadRequest)
		return
	}

	ie := internal.GerarIE(uf)
	response(w, r, R{"ie": ie, "uf": uf})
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
