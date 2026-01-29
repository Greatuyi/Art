# 🎨 Art Decoder

[![Go Version](https://img.shields.io/badge/Go-1.23.2-00ADD8?style=flat&logo=go)](https://golang.org/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

A powerful and efficient tool for encoding and decoding text-based ASCII art using run-length encoding (RLE) compression. Art Decoder provides both a command-line interface (CLI) and a modern web interface for maximum flexibility.

## 📋 Table of Contents

- [Overview](#-overview)
- [Features](#-features)
- [Installation](#-installation)
- [Usage](#-usage)
  - [Command-Line Interface](#command-line-interface)
  - [Web Interface](#web-interface)
- [Encoding Format](#-encoding-format)
- [Project Structure](#-project-structure)
- [API Reference](#-api-reference)
- [Examples](#-examples)
- [Contributing](#-contributing)
- [License](#-license)

## 🌟 Overview

Art Decoder is a Go-based application that compresses and decompresses text-based art using a custom run-length encoding algorithm. It's particularly useful for:

- **Reducing file sizes** of ASCII art with repetitive patterns
- **Storing and transmitting** text-based graphics efficiently
- **Processing** both single-line and multi-line art files
- **Quick visualization** through an intuitive web interface

## ✨ Features

### Core Functionality
- 🔓 **Decode**: Expand compressed art into its original form
- 🔒 **Encode**: Compress repetitive patterns using RLE algorithm
- 📁 **File Support**: Process files or direct string input
- 📝 **Multi-line Processing**: Handle complex multi-line ASCII art
- ⚠️ **Error Detection**: Robust validation and error reporting
- 🎯 **Smart Compression**: Automatically detects optimal compression patterns

### Command-Line Interface
- Simple and intuitive command syntax
- Support for both file and string input
- Multi-line mode with `-m` flag
- Comprehensive error messages

### Web Interface
- ✨ Modern, responsive dark theme design
- ⚡ Real-time encoding/decoding
- 🛠️ HTTP status code indicators (200, 202, 400, 405)
- 📱 Desktop-optimized layout
- 🔁 Easy mode switching between encode/decode
- 🎨 Syntax-highlighted output

## 📦 Installation

### Prerequisites
- Go 1.23.2 or higher
- Git (for cloning the repository)

### Steps

1. **Clone the repository**
   ```bash
   git clone https://gitea.koodsisu.fi/uyioghogho/art.git
   cd art
   ```

2. **Verify installation**
   ```bash
   go version
   ```

3. **Build the project (optional)**
   ```bash
   # Build CLI
   go build -o art-cli ./cmd/cli
   
   # Build server
   go build -o art-server ./cmd/server
   ```

## 🚀 Usage

### Command-Line Interface

#### Basic Syntax
```bash
go run ./cmd/cli <-decode|-encode> [-m] <input_string_or_file>
```

#### Decode Examples

**Decode a string:**
```bash
go run ./cmd/cli -decode "ABC[10 D]EFG"
# Output: ABCDDDDDDDDDDDEFG
```

**Decode a file:**
```bash
go run ./cmd/cli -decode ascii-art/cats.encoded.txt
```

**Decode multi-line input:**
```bash
go run ./cmd/cli -decode -m "[3 A]BC" "[5 X]YZ"
# Output:
# AAABC
# XXXXXYZ
```

#### Encode Examples

**Encode a string:**
```bash
go run ./cmd/cli -encode "#####-_-_-_-_-_-#####"
# Output: [5 #]-[6 _-][5 #]
```

**Encode a file:**
```bash
go run ./cmd/cli -encode ascii-art/cats.txt
```

**Encode multi-line input:**
```bash
go run ./cmd/cli -encode -m "AAABBB" "CCCCCC" "DDEEFF"
# Output:
# [3 A][3 B]
# [6 C]
# [2 D][2 E][2 F]
```

#### Command-Line Options

| Flag | Description |
|------|-------------|
| `-decode` | Decode compressed art to original format |
| `-encode` | Encode art using RLE compression |
| `-m` | Enable multi-line mode |

### Web Interface

#### Starting the Server

1. **Start the web server:**
   ```bash
   go run ./cmd/server
   ```

2. **Access the interface:**
   Open your browser and navigate to:
   ```
   http://localhost:8080
   ```

#### Web Interface Features

- **Decode Mode** (`/decode`): Expand compressed art
- **Encode Mode** (`/encode`): Compress repetitive patterns
- **Status Indicators**: Visual feedback with HTTP status codes
  - 🟢 **200 OK**: Ready for input
  - 🟡 **202 Accepted**: Successfully processed
  - 🔴 **400 Bad Request**: Malformed input
  - 🔴 **405 Method Not Allowed**: Invalid HTTP method

#### Using the Web Interface

1. Navigate to `http://localhost:8080` (redirects to `/decode`)
2. Enter your text in the input field
3. Click "Decode" or switch to "Encode" mode
4. View the result and status code
5. Toggle between modes using the navigation links

## 🔤 Encoding Format

### Format Specification

The encoding uses the following format:
```
[count substring]
```

Where:
- `count`: Number of repetitions (positive integer)
- `substring`: The repeating pattern (one or more characters)
- Space: Single space separator between count and substring

### Encoding Rules

1. **Repetition Threshold**: Only sequences with 2+ repetitions are encoded
2. **Space Handling**: Multiple consecutive spaces are encoded as `[count  ]` (two spaces)
3. **Single Characters**: Non-repeating characters remain unchanged
4. **Optimal Compression**: Algorithm finds the longest repeating substring
5. **Special Characters**: Slashes (`\`, `/`) are preserved as-is

### Examples

| Original | Encoded | Explanation |
|----------|---------|-------------|
| `AAAA` | `[4 A]` | 4 repetitions of 'A' |
| `ABABAB` | `[3 AB]` | 3 repetitions of 'AB' |
| `A B C` | `A B C` | No repetition, unchanged |
| `A    B` | `A[4  ]B` | 4 spaces encoded |
| `ABC[5 D]` | Decoded: `ABCDDDDD` | Bracket notation expanded |

## 📁 Project Structure

```
art/
├── cmd/
│   ├── cli/
│   │   └── main.go          # CLI application entry point
│   └── server/
│       └── server.go        # Web server implementation
├── decoder/
│   ├── decoder.go           # Decoding logic
│   └── encoder.go           # Encoding logic
├── web/
│   ├── static/
│   │   └── style.css        # Web interface styling
│   └── templates/
│       └── index.html       # HTML template
├── ascii-art/               # Sample ASCII art files
├── go.mod                   # Go module definition
└── README.md               # This file
```

### Module Organization

- **`cmd/`**: Application entry points
  - `cli/`: Command-line interface
  - `server/`: HTTP web server
- **`decoder/`**: Core encoding/decoding algorithms
- **`web/`**: Web interface assets
  - `static/`: CSS and static files
  - `templates/`: HTML templates
- **`ascii-art/`**: Sample files for testing

## 📚 API Reference

### Package: `decoder`

#### Functions

##### `Decode(input string, multiLine bool) (string, error)`
Decodes compressed art into its original form.

**Parameters:**
- `input` (string): The encoded string to decode
- `multiLine` (bool): Whether to process as multi-line input

**Returns:**
- `string`: The decoded output
- `error`: Error if decoding fails (malformed input, unbalanced brackets, etc.)

**Example:**
```go
result, err := decoder.Decode("ABC[10 D]EFG", false)
// result: "ABCDDDDDDDDDDDEFG"
```

##### `Encode(input string, multiLine bool) (string, error)`
Encodes text-based art using RLE compression.

**Parameters:**
- `input` (string): The text to encode
- `multiLine` (bool): Whether to process as multi-line input

**Returns:**
- `string`: The encoded output
- `error`: Error if encoding fails (empty input, malformed data, etc.)

**Example:**
```go
result, err := decoder.Encode("AAABBBCCC", false)
// result: "[3 A][3 B][3 C]"
```

### Error Handling

The decoder package returns descriptive errors for various scenarios:

| Error | Description |
|-------|-------------|
| `"unbalanced brackets"` | Missing closing bracket `]` |
| `"unbalanced brackets: unexpected ']'"` | Unexpected closing bracket |
| `"malformed argument: expected [count char]"` | Invalid format inside brackets |
| `"first argument is not a number"` | Count is not a valid integer |
| `"count must be non-negative"` | Negative count value |
| `"second argument is empty"` | No substring after count |
| `"empty input"` | Empty string provided to encoder |

## 💡 Examples

### Example 1: Simple Pattern Compression
```bash
# Input
go run ./cmd/cli -encode "XXXXXXXXXX"

# Output
[10 X]
```

### Example 2: Complex Multi-line Art
```bash
# Input file: banner.txt
###########
#         #
#  HELLO  #
#         #
###########

# Encode
go run ./cmd/cli -encode banner.txt

# Output
[11 #]
#[9  ]#
#[2  ]HELLO[2  ]#
#[9  ]#
[11 #]
```

### Example 3: Decoding Compressed Art
```bash
# Input
go run ./cmd/cli -decode "[5 *][3 -][5 *]"

# Output
*****---*****
```

### Example 4: Web Interface Workflow
1. Start server: `go run ./cmd/server`
2. Open browser: `http://localhost:8080/encode`
3. Input: `AAAAABBBBBCCCCC`
4. Click "Encode"
5. Output: `[5 A][5 B][5 C]`
6. Status: `202 Accepted`

## 🤝 Contributing

Contributions are welcome! Here's how you can help:

1. **Fork the repository**
2. **Create a feature branch**
   ```bash
   git checkout -b feature/amazing-feature
   ```
3. **Commit your changes**
   ```bash
   git commit -m 'Add some amazing feature'
   ```
4. **Push to the branch**
   ```bash
   git push origin feature/amazing-feature
   ```
5. **Open a Pull Request**

### Development Guidelines

- Follow Go best practices and conventions
- Add tests for new features
- Update documentation as needed
- Ensure code is properly formatted (`go fmt`)
- Run tests before submitting (`go test ./...`)

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- Built with Go 1.23.2
- Inspired by classic run-length encoding algorithms
- Designed for ASCII art enthusiasts and developers

## 📞 Support

For issues, questions, or suggestions:
- Open an issue on the repository
- Contact: [Your contact information]

---

**Made with ❤️ by the Art Decoder Team**
