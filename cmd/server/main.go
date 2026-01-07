package main

import (
	"html/template"
	"log"
	"math/rand"
	"net/http"
)

type Bar struct {
	Value  int
	X      int
	Y      int
	Width  int
	Height int
}

var templates *template.Template

func main() {
	templates = template.Must(template.ParseGlob("web/templates/*.html"))

	mux := http.NewServeMux()

	fs := http.FileServer(http.Dir("web/static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	mux.HandleFunc("GET /show-button", showButtonHandler)
	mux.HandleFunc("GET /render-graph", renderGraphHandler)
	mux.HandleFunc("GET /{$}", indexHandler)

	log.Println("Listening on :8000...")
	log.Fatalln(http.ListenAndServe(":8000", mux))
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	err := templates.ExecuteTemplate(w, "index.html", nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func showButtonHandler(w http.ResponseWriter, r *http.Request) {
	err := templates.ExecuteTemplate(w, "show-button.html", nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func renderGraphHandler(w http.ResponseWriter, r *http.Request) {
	const (
		chartWidth  = 600
		chartHeight = 400
		numBars     = 10
	)
	barWidth := chartWidth / numBars

	bars := make([]Bar, numBars)
	for i := range numBars {
		value := rand.Intn(100)
		height := (value * chartHeight) / 100
		bars[i] = Bar{
			Value:  value,
			X:      i * barWidth,
			Y:      chartHeight - height,
			Width:  barWidth - 2,
			Height: height,
		}
	}

	err := templates.ExecuteTemplate(w, "graph.html", bars)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
