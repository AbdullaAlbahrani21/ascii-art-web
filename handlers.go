package main

import (
	"errors"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"strings"
)

var allowedBanners = map[string]struct{}{
	"standard":   {},
	"shadow":     {},
	"thinkertoy": {},
}

// Home page handler
// Home page handler
func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r) // sends 404 and body
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	renderTemplate(w, http.StatusOK, "", "")
}

// ASCII art generator handler
func asciiArtHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "400 Bad Request - Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	text := r.FormValue("text")
	banner := r.FormValue("banner")

	if _, ok := allowedBanners[banner]; !ok {
		renderTemplate(w, "", "400 Bad Request - Invalid banner. Allowed: standard, shadow, thinkertoy.")
		log.Printf("invalid banner request from %s: %q", r.RemoteAddr, banner)
		renderTemplate(w, http.StatusBadRequest, "", "400 Bad Request - Invalid banner. Allowed: standard, shadow, thinkertoy.")
		return
	}

	if len(text) > 1000 {
		log.Printf("invalid maxlength request from %s: %q", r.RemoteAddr, banner)
		renderTemplate(w, http.StatusBadRequest, "", "400 Bad Request - Exceeded max character length: 1000")
		return
	}

	text = strings.ReplaceAll(text, "\r\n", "\n")

	result, err := GenerateASCII(text, banner)
	if err != nil {
		switch {
		case strings.HasPrefix(err.Error(), "unsupported char"):
			renderTemplate(w, http.StatusBadRequest, "", "400 Bad Request - Input contains unsupported characters. Only ASCII 32–126 allowed.")
		case errors.Is(err, fs.ErrNotExist):
			renderTemplate(w, http.StatusNotFound, "", "404 Not Found - Banner not found.")
		default:
			renderTemplate(w, http.StatusInternalServerError, "", "500 Internal Server Error - while generating ASCII art.")
		}
		return
	}

	renderTemplate(w, http.StatusOK, result, "")
}

func renderTemplate(w http.ResponseWriter, status int, result, errMsg string) {
	// Set the status BEFORE writing body
	if status == 0 {
		status = http.StatusOK
	}
	w.WriteHeader(status)

	tmpl, err := template.ParseFiles("mainpage.html")
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			http.Error(w, "template not found", http.StatusNotFound)
		} else {
			http.Error(w, "could not load page", http.StatusInternalServerError)
		}
		return
	}

	data := struct {
		Result string
		Error  string
	}{
		Result: result,
		Error:  errMsg,
	}

	_ = tmpl.Execute(w, data)
}
