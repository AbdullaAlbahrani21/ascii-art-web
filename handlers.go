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
func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	renderTemplate(w, "", "")
}

// ASCII art generator handler
func asciiArtHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "400 Bad Request - Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	text := r.FormValue("text")
	banner := r.FormValue("banner")

	// Validate banner
	if _, ok := allowedBanners[banner]; !ok {
		renderTemplate(w, "", "400 Bad Request - Invalid banner. Allowed: standard, shadow, thinkertoy.")
		log.Printf("invalid banner request from %s: %q", r.RemoteAddr, banner)
		return
	}

	// Normalize newlines (Windows vs Linux/Mac)
	text = strings.ReplaceAll(text, "\r\n", "\n")

	// Generate ASCII art
	result, err := GenerateASCII(text, banner)
	if err != nil {
		// Unsupported characters
		if strings.HasPrefix(err.Error(), "unsupported char") {
			renderTemplate(w, "", "400 Bad Requst - Input contains unsupported characters. Only ASCII 32–126 allowed.")
			return
		}
		// Banner not found
		if errors.Is(err, fs.ErrNotExist) {
			renderTemplate(w, "", "404 Not Found - Banner not found.")
			return
		}
		// Fallback error
		renderTemplate(w, "", "500 Internal server error - while generating ASCII art.")
		return
	}

	// Success
	renderTemplate(w, result, "")
}

// Template rendering helper
func renderTemplate(w http.ResponseWriter, result string, errMsg string) {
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

	tmpl.Execute(w, data)
}
