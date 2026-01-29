// Package main provides the command-line interface for the Art Decoder application.
// It allows users to encode and decode text-based ASCII art using run-length encoding (RLE).
// The CLI supports both single-line and multi-line processing, as well as file input.
package main

import (
	"Art/decoder" // Import the decoder package for encoding/decoding functionality
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// main is the entry point for the CLI application.
// It parses command-line arguments, validates input, and processes encoding/decoding requests.
func main() {
	// Check if there are enough arguments (minimum: program name, mode flag, and input)
	if len(os.Args) < 3 {
		// Display usage information if arguments are insufficient
		fmt.Println("Usage: go run . <-decode|-encode> [-m] <input_string_or_file>")
		fmt.Println("       go run . <-decode|-encode> [-m] <input_string_1> <input_string_2> ...")
		return
	}

	// Extract the mode flag (-decode or -encode) from the first argument
	mode := os.Args[1]

	// Validate that the mode is either -decode or -encode
	if mode != "-decode" && mode != "-encode" {
		fmt.Println("Error: First argument must be -decode or -encode")
		return
	}

	// Initialize variables for input processing
	var inputs []string // Stores all input strings or file paths
	multiLine := false  // Flag to indicate multi-line processing mode

	// Parse arguments starting from the second one (after the mode flag)
	// This loop extracts the -m flag and all input strings
	for i := 2; i < len(os.Args); i++ {
		arg := os.Args[i]
		if arg == "-m" {
			// Enable multi-line mode if -m flag is present
			multiLine = true
		} else {
			// Add non-flag arguments to the inputs slice
			inputs = append(inputs, arg)
		}
	}

	// Determine if the input is a file path or direct string input
	var content string

	// If there's only one input and it appears to be a file path, read the file
	if len(inputs) == 1 && isFilePath(inputs[0]) {
		filePath := inputs[0]

		// Resolve the absolute path for better error reporting
		absPath, err := filepath.Abs(filePath)
		if err != nil {
			fmt.Println("Error: Unable to resolve file path")
			return
		}
		fmt.Println("Resolved file path:", absPath)

		// Read the entire file content into memory
		fileContent, err := os.ReadFile(filePath)
		if err != nil {
			fmt.Println("Error: Unable to read file")
			return
		}
		content = string(fileContent)
	} else {
		// Process direct string input (not a file)
		if multiLine {
			// In multi-line mode, treat each input as a separate line
			// Join inputs with newline characters
			content = strings.Join(inputs, "\n")
		} else {
			// In single-line mode, concatenate all inputs without separators
			content = strings.Join(inputs, "")
		}
	}

	// Process the content based on the selected mode (encode or decode)
	if mode == "-encode" {
		// Encode mode: compress the input using RLE
		var encoded string
		var err error

		// Call the appropriate encoder function based on multi-line flag
		if multiLine {
			encoded, err = decoder.Encode(content, true)
		} else {
			encoded, err = decoder.Encode(content, false)
		}

		// Handle encoding errors (e.g., empty input, malformed data)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		// Output the encoded result
		fmt.Println(encoded)
	} else {
		// Decode mode: expand compressed art to original form
		var decoded string
		var err error

		// Call the appropriate decoder function based on multi-line flag
		if multiLine {
			decoded, err = decoder.Decode(content, true)
		} else {
			decoded, err = decoder.Decode(content, false)
		}

		// Handle decoding errors (e.g., unbalanced brackets, invalid format)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		// Output the decoded result
		fmt.Println(decoded)
	}
}

// isFilePath checks if the input string is likely a file path by examining its extension.
// It returns true if the input ends with a recognized file extension for text-based art.
//
// Parameters:
//   - input: The string to check for file extension
//
// Returns:
//   - bool: true if the input has a recognized file extension, false otherwise
func isFilePath(input string) bool {
	// List of common file extensions for text-based art files
	// This can be extended to include additional extensions as needed
	extensions := []string{".art", ".encoded", ".txt"}

	// Check if the input ends with any of the recognized extensions
	for _, ext := range extensions {
		if strings.HasSuffix(input, ext) {
			return true
		}
	}

	// Return false if no matching extension is found
	return false
}
