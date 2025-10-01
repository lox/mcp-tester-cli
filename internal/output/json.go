package output

import (
	"bytes"
	"encoding/json"
	"os"

	jsonpretty "github.com/ansidev/json-pretty"
	"golang.org/x/term"
)

// FormatJSON formats JSON for output, with colors if stdout is a TTY
func FormatJSON(data json.RawMessage, pretty bool, noColor bool) (string, error) {
	if !pretty {
		return string(data), nil
	}

	// First, pretty format the JSON
	var buf bytes.Buffer
	if err := json.Indent(&buf, data, "", "  "); err != nil {
		return string(data), err
	}

	// Check if stdout is a TTY and colors are not disabled
	isTerminal := term.IsTerminal(int(os.Stdout.Fd()))

	if isTerminal && !noColor {
		// Use colored output for TTY
		coloredJSON := jsonpretty.Color(buf.Bytes(), jsonpretty.TerminalStyle)
		return string(coloredJSON), nil
	}

	// Return regular pretty printed JSON for non-TTY or when colors are disabled
	return buf.String(), nil
}