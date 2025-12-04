# Diary

A simple command-line diary/journal application written in Go. Store and search your personal diary entries as timestamped YAML files.

## Features

- **Create entries**: Generate new diary entries with automatic timestamps
- **Search entries**: Find entries by keywords with case-insensitive search
- **YAML storage**: Human-readable YAML format for easy manual editing
- **Tagging support**: Organize entries with tags (data structure ready)
- **AND search logic**: Multiple search keywords match entries containing ALL terms

## Installation

### Prerequisites

- Go 1.25.4 or higher

### Build from source

```bash
make build
```

Or build and install to your `$GOPATH/bin`:

```bash
make install
```

## Usage

### Create a new diary entry

```bash
diary new
```

This creates a new YAML file in the entries directory with the current timestamp as the filename.

### Search diary entries

Search for entries containing specific keywords:

```bash
diary search keyword1
```

Search for entries containing ALL specified keywords (AND logic):

```bash
diary search keyword1 keyword2 keyword3
```

Search is case-insensitive and matches against the entry text content.

## Configuration

The diary directory is currently hardcoded in `cmd/diary/main.go`:

```go
const diaryDir = "/Users/jack/git/diary/entries"
```

Update this path to your desired diary storage location.

## Entry Format

Diary entries are stored as YAML files with the following structure:

```yaml
date: 2024-08-05 11:56:43
text: >-
  Your diary entry text goes here.
  Multiple lines are supported.
```

The filename is automatically generated based on the creation timestamp (e.g., `2024-08-05 11:56:43.yml`).

## Project Structure

```
diary/
├── cmd/
│   └── diary/
│       └── main.go              # Application entry point
├── internal/
│   ├── diaryentry/
│   │   └── entry.go             # Core diary entry logic and data structures
│   └── utils/
│       ├── fileutils.go         # File operations utilities
│       └── errormessages.go     # Usage messages
├── entries/                     # Diary entries storage directory
├── go.mod                       # Go module definition
├── go.sum                       # Go dependencies
└── Makefile                     # Build commands
```

## Development

### Dependencies

- `gopkg.in/yaml.v3` - YAML parsing and marshaling
- `github.com/sirupsen/logrus` - Structured logging

### Building

```bash
go build ./cmd/diary
```

### Running

```bash
./diary [command] [options]
```

## Examples

Create a new entry:

```bash
$ diary new
INFO[0000] Creating new diary entry for /Users/jack/git/diary/entries/2024-08-18 21:37:02.yml
```

Search for entries about "decision-making":

```bash
$ diary search decision
INFO[0000] Searching for entries matching ALL of: [decision]
INFO[0000] Found 1 entries matching ALL of: [decision]
INFO[0000] Entry Date: 2024-08-05 11:56:43
Content:
i needed to make a decision
```

Search with multiple keywords:

```bash
$ diary search needed decision
INFO[0000] Searching for entries matching ALL of: [needed decision]
INFO[0000] Found 1 entries matching ALL of: [needed decision]
```

## License

This project is personal software. Contact the author for licensing information.
