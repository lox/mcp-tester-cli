package parser

import (
	"encoding/json"
	"strings"

	"github.com/buildkite/shellwords"
)

// InteractiveCommand represents a parsed command from interactive mode
type InteractiveCommand struct {
	Command string
	Args    []string
}

// ParseInteractiveCommand parses an interactive command line using shell-style parsing
func ParseInteractiveCommand(line string) (*InteractiveCommand, error) {
	parts, err := shellwords.Split(line)
	if err != nil {
		return nil, err
	}

	if len(parts) == 0 {
		return &InteractiveCommand{}, nil
	}

	return &InteractiveCommand{
		Command: parts[0],
		Args:    parts[1:],
	}, nil
}

// ToArguments converts arguments to a map for tool calls
func (cmd *InteractiveCommand) ToArguments() (interface{}, error) {
	if len(cmd.Args) == 0 {
		return nil, nil
	}

	// If there's a single JSON argument, use it directly
	if len(cmd.Args) == 1 && (strings.HasPrefix(cmd.Args[0], "{") || strings.HasPrefix(cmd.Args[0], "[")) {
		var result interface{}
		if err := json.Unmarshal([]byte(cmd.Args[0]), &result); err != nil {
			return nil, err
		}
		return result, nil
	}

	// Otherwise, collect key=value pairs
	args := make(map[string]interface{})
	for _, arg := range cmd.Args {
		idx := strings.Index(arg, "=")
		if idx == -1 {
			continue // Skip arguments that aren't key=value pairs
		}

		key := arg[:idx]
		value := arg[idx+1:]

		// Try to parse value as JSON (for numbers, booleans, arrays)
		var jsonVal interface{}
		if err := json.Unmarshal([]byte(value), &jsonVal); err == nil {
			args[key] = jsonVal
		} else {
			// Use as string
			args[key] = value
		}
	}

	if len(args) > 0 {
		return args, nil
	}

	return nil, nil
}