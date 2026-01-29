// Package decoder provides run-length encoding (RLE) and decoding functionality
// for text-based ASCII art. It supports both single-line and multi-line processing.
package decoder

import (
	"errors"
	"strconv"
	"strings"
)

// Decode decodes the input string from RLE compressed format into its original text-based art.
// It processes encoded segments in the format [count substring] and expands them.
//
// Parameters:
//   - input: The encoded string to decode (may contain [count substring] patterns)
//   - multiLine: If true, processes input as multiple lines separated by newlines
//
// Returns:
//   - string: The decoded output with all encoded segments expanded
//   - error: Error if the input is malformed (unbalanced brackets, invalid format, etc.)
//
// Example:
//
//	Decode("ABC[3 D]EFG", false) returns "ABCDDDEFG"
func Decode(input string, multiLine bool) (string, error) {
	if multiLine {
		return decodeMultiLine(input)
	}
	return decodeSingleLine(input)
}

// decodeSingleLine decodes a single line of encoded input.
// It parses the input character by character, identifying and expanding encoded segments.
//
// Encoded segments have the format: [count substring]
// Where count is a non-negative integer and substring is the pattern to repeat.
//
// Parameters:
//   - input: A single line of encoded text
//
// Returns:
//   - string: The decoded line with all patterns expanded
//   - error: Error if brackets are unbalanced or format is invalid
func decodeSingleLine(input string) (string, error) {
	var result strings.Builder
	i := 0

	// Process each character in the input
	for i < len(input) {
		switch input[i] {
		case '[':
			// Found the start of an encoded segment
			// Find the matching closing bracket
			j := i + 1
			for j < len(input) && input[j] != ']' {
				j++
			}

			// Check if we found a closing bracket
			if j >= len(input) {
				return "", errors.New("unbalanced brackets")
			}

			// Extract the content between brackets (e.g., "3 ABC")
			segment := input[i+1 : j]

			// Split the segment into count and substring
			// Expected format: "count substring" (separated by a single space)
			parts := strings.SplitN(segment, " ", 2)
			if len(parts) != 2 {
				return "", errors.New("malformed argument: expected [count char]")
			}

			// Parse the count as an integer
			count, err := strconv.Atoi(parts[0])
			if err != nil {
				return "", errors.New("first argument is not a number")
			}

			// Validate that count is non-negative
			if count < 0 {
				return "", errors.New("count must be non-negative")
			}

			// Verify that there's exactly one space after the count
			// This ensures strict format compliance
			if !strings.HasPrefix(segment, parts[0]+" ") {
				return "", errors.New("malformed argument: expected single space after count")
			}

			// Validate that the substring is not empty
			if len(parts[1]) == 0 {
				return "", errors.New("second argument is empty")
			}

			// Expand the encoded segment by repeating the substring 'count' times
			result.WriteString(strings.Repeat(parts[1], count))

			// Move the index past the closing bracket
			i = j + 1
		case ']':
			// Found a closing bracket without a matching opening bracket
			return "", errors.New("unbalanced brackets: unexpected ']'")
		default:
			// Regular character (not part of an encoded segment)
			// Copy it directly to the result
			result.WriteByte(input[i])
			i++
		}
	}

	return result.String(), nil
}

// decodeMultiLine decodes multi-line encoded input.
// It splits the input by newlines and decodes each line independently.
//
// Parameters:
//   - input: Multi-line encoded text (lines separated by \n)
//
// Returns:
//   - string: The decoded multi-line output
//   - error: Error if any line fails to decode
func decodeMultiLine(input string) (string, error) {
	// Split the input into individual lines
	lines := strings.Split(input, "\n")
	var result strings.Builder

	// Decode each line independently
	for _, line := range lines {
		decoded, err := decodeSingleLine(line)
		if err != nil {
			// If any line fails to decode, return the error
			return "", err
		}

		// Append the decoded line to the result
		result.WriteString(decoded)
		result.WriteString("\n")
	}

	// Remove the trailing newline added by the loop
	return strings.TrimSuffix(result.String(), "\n"), nil
}
