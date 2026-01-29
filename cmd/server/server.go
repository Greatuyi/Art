// Package main provides the web server interface for the Art Decoder application.
// It serves an HTTP-based interface for encoding and decoding ASCII art using RLE compression.
// The server provides two main endpoints: /decode and /encode, with visual status indicators.
package main

import (
	"Art/decoder"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

// PageData represents the data structure passed to HTML templates.
// It contains all the information needed to render the web interface,
// including input/output text, status codes, and UI state.
type PageData struct {
	Title       string // Page title displayed in the browser
	Content     string // Output content (encoded or decoded result)
	StatusCode  int    // HTTP status code (200, 202, 400, 405)
	StatusText  string // Human-readable status message
	InputText   string // User's input text (preserved for display)
	Operation   string // Current operation mode ("encode" or "decode")
	StatusClass string // CSS class for status styling (e.g., "status-200")
}

// main is the entry point for the web server.
// It configures routes, static file serving, and starts the HTTP server on port 8080.
func main() {
	// Get the current working directory to resolve paths for static files and templates
	projectRoot, err := os.Getwd()
	if err != nil {
		log.Fatalf("Error getting working directory: %v", err)
	}

	// Setup static files handler to serve CSS, JavaScript, and other assets
	// The /static/ URL prefix is stripped before serving files from web/static/
	staticPath := filepath.Join(projectRoot, "web", "static")
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir(staticPath))))

	// Setup HTTP routes for the application
	// Root path redirects to the decode page
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/decode", http.StatusFound)
	})

	// Register handlers for decode and encode endpoints
	http.HandleFunc("/decode", decodeHandler)
	http.HandleFunc("/encode", encodeHandler)

	// Display server startup message with the URL
	fmt.Println("Server running at: http://localhost:8080")

	// Start the HTTP server on port 8080
	// log.Fatal ensures any server errors are logged and the program exits
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// getStatusClass returns the appropriate CSS class name for a given HTTP status code.
// This allows the UI to visually distinguish between different status types.
//
// Parameters:
//   - statusCode: The HTTP status code to map to a CSS class
//
// Returns:
//   - string: CSS class name (e.g., "status-200", "status-400")
func getStatusClass(statusCode int) string {
	switch statusCode {
	case http.StatusOK:
		return "status-200"
	case http.StatusAccepted:
		return "status-202"
	case http.StatusBadRequest:
		return "status-400"
	case http.StatusMethodNotAllowed:
		return "status-405"
	default:
		return "status-200"
	}
}

// decodeHandler handles HTTP requests for the /decode endpoint.
// It processes both GET requests (to display the form) and POST requests (to decode input).
//
// GET requests: Display the decode interface with default status
// POST requests: Decode the submitted text and display the result
//
// Parameters:
//   - w: HTTP response writer for sending the response
//   - r: HTTP request containing method, headers, and form data
func decodeHandler(w http.ResponseWriter, r *http.Request) {
	// Handle GET requests: display the decode form
	if r.Method == http.MethodGet {
		data := PageData{
			Title:       "Art decoder interface",
			Operation:   "decode",
			StatusCode:  http.StatusOK,
			StatusText:  "Status: 200 OK",
			StatusClass: getStatusClass(http.StatusOK),
		}
		renderTemplate(w, data)
		return
	}

	// Reject non-POST requests (only GET and POST are allowed)
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	// Extract the input text from the form submission
	inputText := r.FormValue("inputText")

	// Initialize page data with the user's input
	data := PageData{
		Title:     "Art decoder interface",
		InputText: inputText,
		Operation: "decode",
	}

	// Validate that input is not empty
	if inputText == "" {
		data.StatusCode = http.StatusBadRequest
		data.StatusText = "Status: 400 Malformed Input"
		data.StatusClass = getStatusClass(http.StatusBadRequest)
		w.WriteHeader(http.StatusBadRequest)
		renderTemplate(w, data)
		return
	}

	// Attempt to decode the input text
	result, err := decoder.Decode(inputText, false)
	if err != nil {
		// Handle decoding errors (e.g., unbalanced brackets, invalid format)
		data.StatusCode = http.StatusBadRequest
		data.StatusText = "Status: 400 Malformed Input"
		data.StatusClass = getStatusClass(http.StatusBadRequest)
		w.WriteHeader(http.StatusBadRequest)
		renderTemplate(w, data)
		return
	}

	// Successfully decoded: set success status and result
	data.StatusCode = http.StatusAccepted
	data.StatusText = "Status: 202 Accepted"
	data.StatusClass = getStatusClass(http.StatusAccepted)
	data.Content = result
	w.WriteHeader(http.StatusAccepted)
	renderTemplate(w, data)
}

// encodeHandler handles HTTP requests for the /encode endpoint.
// It processes both GET requests (to display the form) and POST requests (to encode input).
//
// GET requests: Display the encode interface with default status
// POST requests: Encode the submitted text and display the result
//
// Parameters:
//   - w: HTTP response writer for sending the response
//   - r: HTTP request containing method, headers, and form data
func encodeHandler(w http.ResponseWriter, r *http.Request) {
	// Handle GET requests: display the encode form
	if r.Method == http.MethodGet {
		data := PageData{
			Title:       "Art decoder interface",
			Operation:   "encode",
			StatusCode:  http.StatusOK,
			StatusText:  "Status: 200 OK",
			StatusClass: getStatusClass(http.StatusOK),
		}
		renderTemplate(w, data)
		return
	}

	// Reject non-POST requests (only GET and POST are allowed)
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	// Extract the input text from the form submission
	inputText := r.FormValue("inputText")

	// Initialize page data with the user's input
	data := PageData{
		Title:     "Art decoder interface",
		InputText: inputText,
		Operation: "encode",
	}

	// Validate that input is not empty
	if inputText == "" {
		data.StatusCode = http.StatusBadRequest
		data.StatusText = "Status: 400 Malformed Input"
		data.StatusClass = getStatusClass(http.StatusBadRequest)
		w.WriteHeader(http.StatusBadRequest)
		renderTemplate(w, data)
		return
	}

	// Attempt to encode the input text
	result, err := decoder.Encode(inputText, false)
	if err != nil {
		// Handle encoding errors (e.g., empty input, malformed data)
		data.StatusCode = http.StatusBadRequest
		data.StatusText = "Status: 400 Malformed Input"
		data.StatusClass = getStatusClass(http.StatusBadRequest)
		w.WriteHeader(http.StatusBadRequest)
		renderTemplate(w, data)
		return
	}

	// Successfully encoded: set success status and result
	data.StatusCode = http.StatusAccepted
	data.StatusText = "Status: 202 Accepted"
	data.StatusClass = getStatusClass(http.StatusAccepted)
	data.Content = result
	w.WriteHeader(http.StatusAccepted)
	renderTemplate(w, data)
}

// renderTemplate loads and executes the HTML template with the provided data.
// It handles template parsing, execution, and error reporting.
//
// The template file is located at web/templates/index.html relative to the project root.
//
// Parameters:
//   - w: HTTP response writer for sending the rendered HTML
//   - data: PageData struct containing all template variables
func renderTemplate(w http.ResponseWriter, data PageData) {
	// Get the current working directory to resolve the template path
	projectRoot, err := os.Getwd()
	if err != nil {
		http.Error(w, fmt.Sprintf("Error getting working directory: %v", err), http.StatusInternalServerError)
		return
	}

	// Construct the full path to the HTML template
	tmplPath := filepath.Join(projectRoot, "web", "templates", "index.html")

	// Parse the template file
	tmpl, err := template.ParseFiles(tmplPath)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error loading template: %v", err), http.StatusInternalServerError)
		return
	}

	// Execute the template with the provided data and write to the response
	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error executing template: %v", err), http.StatusInternalServerError)
	}
}
