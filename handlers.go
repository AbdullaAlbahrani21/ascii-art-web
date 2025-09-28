package main

import (
	"html/template"
	"net/http"
	"strings"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("mainpage.html")
	if err != nil {
		http.Error(w, "Could not load page", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, nil)
}

func asciiArtHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	// Get user input from textarea
	text := r.FormValue("text")
	banner := r.FormValue("banner")

	lines := strings.Split(text, "\n")
	asciiLines := []string{}

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		asciiLine, err := GenerateASCII(line, banner)
		if err != nil {
			http.Error(w, "Error generating ASCII art", http.StatusInternalServerError)
			return
		}
		asciiLines = append(asciiLines, asciiLine)
	}

	result := strings.Join(asciiLines, "\n")

	tmpl, err := template.ParseFiles("mainpage.html")
	if err != nil {
		http.Error(w, "Could not load page", http.StatusInternalServerError)
		return
	}

	data := struct {
		Result string
	}{
		Result: result,
	}

	tmpl.Execute(w, data)
}
