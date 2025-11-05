package main

import (
	"log"
	"net/http"

	"github.com/seandisero/trapdoor"
)

type API struct {
	trapdoor *trapdoor.Trapdoor
}

func NewAPI() *API {
	return &API{}
}

func (api *API) ServeHTTP(w http.ResponseWriter, r *http.Request) {}

func main() {
	port := ":8080"

	api := NewAPI()
	mux := http.NewServeMux()

	mux.Handle("/", api)
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(frontPage))
	})

	mux.HandleFunc("GET /this/is/a/long/endpoint/withlotsoftest", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("this is a long endpoint"))
	})

	var err error
	api.trapdoor, err = trapdoor.NewTrapdoor(
		"http://localhost:8080",
		trapdoor.WithServeMux(mux),
	)
	if err != nil {
		log.Fatal(err)
	}

	server := http.Server{
		Addr:    port,
		Handler: mux,
	}

	log.Fatal(server.ListenAndServe())
}

const frontPage = `
<!DOCTYPE html>
<script src="https://unpkg.com/htmx.org@1.9.10/dist/htmx.min.js"></script>
<form hx-post="/trapdoor/shorten" hx-target="#result">
<input name="url" placeholder="Enter URL">
<input name="shortName" placeholder="Enter short URL endpoint">
<button>Shorten</button>
</form>
<div id="result"></div>
`
