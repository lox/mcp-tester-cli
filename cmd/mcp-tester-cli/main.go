package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/alecthomas/kong"
	"github.com/chzyer/readline"
	"github.com/lox/mcp-tester-cli/internal/mcp"
	"github.com/lox/mcp-tester-cli/internal/output"
	"github.com/lox/mcp-tester-cli/internal/parser"
)

// CLI Commands
type CLI struct {
	Debug   bool `help:"Enable debug output" short:"d"`
	Pretty  bool `help:"Pretty print JSON output" short:"p" default:"true"`
	NoColor bool `help:"Disable colored output" short:"n"`

	List        ListCmd        `cmd:"" help:"List available tools, resources, or prompts"`
	Call        CallCmd        `cmd:"" help:"Call a tool with arguments"`
	Initialize  InitCmd        `cmd:"" help:"Initialize connection to MCP server"`
	Resources   ResourcesCmd   `cmd:"" help:"Interact with server resources"`
	Prompts     PromptsCmd     `cmd:"" help:"Interact with server prompts"`
	Interactive InteractiveCmd `cmd:"" help:"Start interactive session"`
	Raw         RawCmd         `cmd:"" help:"Send raw JSON-RPC request"`
}

type ListCmd struct {
	Command []string `arg:"" help:"MCP server command and arguments" required:""`
	Type    string   `help:"Type to list (tools|resources|prompts)" default:"tools"`
}

func (cmd *ListCmd) Run(ctx *CLI) error {
	client, err := mcp.NewClient(cmd.Command[0], cmd.Command[1:], ctx.Debug)
	if err != nil {
		return err
	}
	defer client.Close()

	// Initialize first
	if err := client.Initialize(); err != nil {
		return err
	}

	// Send list request
	method := fmt.Sprintf("%s/list", cmd.Type)
	response, err := client.SendRequest(method, nil)
	if err != nil {
		return err
	}

	if response.Error != nil {
		return fmt.Errorf("server error: %s", response.Error.Message)
	}

	// Format output
	output, err := output.FormatJSON(response.Result, ctx.Pretty, ctx.NoColor)
	if err != nil {
		return err
	}
	fmt.Println(output)

	return nil
}

type CallCmd struct {
	Command []string          `arg:"" help:"MCP server command and arguments" required:""`
	Tool    string            `help:"Tool name to call" required:"" short:"t"`
	Args    map[string]string `help:"Tool arguments as key=value pairs" short:"a"`
	Json    string            `help:"JSON arguments for the tool" short:"j"`
	File    string            `help:"Read arguments from JSON file" short:"f"`
}

func (cmd *CallCmd) Run(ctx *CLI) error {
	client, err := mcp.NewClient(cmd.Command[0], cmd.Command[1:], ctx.Debug)
	if err != nil {
		return err
	}
	defer client.Close()

	// Initialize
	if err := client.Initialize(); err != nil {
		return err
	}

	// Parse arguments - priority: File > Json > Args
	var args interface{}
	if cmd.File != "" {
		data, err := os.ReadFile(cmd.File)
		if err != nil {
			return fmt.Errorf("failed to read file: %w", err)
		}
		if err := json.Unmarshal(data, &args); err != nil {
			return fmt.Errorf("failed to parse JSON from file: %w", err)
		}
	} else if cmd.Json != "" {
		if err := json.Unmarshal([]byte(cmd.Json), &args); err != nil {
			return fmt.Errorf("failed to parse JSON arguments: %w", err)
		}
	} else if cmd.Args != nil && len(cmd.Args) > 0 {
		// Convert map[string]string to map[string]interface{}
		// Try to parse values as JSON first (for numbers, booleans, arrays)
		argsMap := make(map[string]interface{})
		for k, v := range cmd.Args {
			// Try to parse as JSON value
			var jsonVal interface{}
			if err := json.Unmarshal([]byte(v), &jsonVal); err == nil {
				argsMap[k] = jsonVal
			} else {
				// If not valid JSON, use as string
				argsMap[k] = v
			}
		}
		args = argsMap
	}

	// Call tool
	params := map[string]interface{}{
		"name": cmd.Tool,
	}
	if args != nil {
		params["arguments"] = args
	}

	response, err := client.SendRequest("tools/call", params)
	if err != nil {
		return err
	}

	if response.Error != nil {
		return fmt.Errorf("server error: %s", response.Error.Message)
	}

	// Format output
	output, err := output.FormatJSON(response.Result, ctx.Pretty, ctx.NoColor)
	if err != nil {
		return err
	}
	fmt.Println(output)

	return nil
}

type InitCmd struct {
	Command []string `arg:"" help:"MCP server command and arguments" required:""`
}

func (cmd *InitCmd) Run(ctx *CLI) error {
	client, err := mcp.NewClient(cmd.Command[0], cmd.Command[1:], ctx.Debug)
	if err != nil {
		return err
	}
	defer client.Close()

	response, err := client.SendRequest("initialize", map[string]interface{}{
		"clientInfo": map[string]string{
			"name":    "mcp-tester",
			"version": "0.1.0",
		},
		"capabilities":    map[string]interface{}{},
		"protocolVersion": "2024-11-05",
	})
	if err != nil {
		return err
	}

	if response.Error != nil {
		return fmt.Errorf("server error: %s", response.Error.Message)
	}

	// Format output
	output, err := output.FormatJSON(response.Result, ctx.Pretty, ctx.NoColor)
	if err != nil {
		return err
	}
	fmt.Println(output)

	return nil
}

type ResourcesCmd struct {
	Command  []string `arg:"" help:"MCP server command and arguments" required:""`
	List     bool     `help:"List available resources" short:"l"`
	Read     string   `help:"Read resource by URI" short:"r"`
	Template string   `help:"Get resource template by URI" short:"t"`
}

func (cmd *ResourcesCmd) Run(ctx *CLI) error {
	client, err := mcp.NewClient(cmd.Command[0], cmd.Command[1:], ctx.Debug)
	if err != nil {
		return err
	}
	defer client.Close()

	// Initialize
	if err := client.Initialize(); err != nil {
		return err
	}

	var response *mcp.JSONRPCResponse

	if cmd.List {
		response, err = client.SendRequest("resources/list", nil)
	} else if cmd.Read != "" {
		response, err = client.SendRequest("resources/read", map[string]string{
			"uri": cmd.Read,
		})
	} else if cmd.Template != "" {
		response, err = client.SendRequest("resources/templates/get", map[string]string{
			"uri": cmd.Template,
		})
	} else {
		return fmt.Errorf("specify --list, --read, or --template")
	}

	if err != nil {
		return err
	}

	if response.Error != nil {
		return fmt.Errorf("server error: %s", response.Error.Message)
	}

	// Format output
	output, err := output.FormatJSON(response.Result, ctx.Pretty, ctx.NoColor)
	if err != nil {
		return err
	}
	fmt.Println(output)

	return nil
}

type PromptsCmd struct {
	Command []string          `arg:"" help:"MCP server command and arguments" required:""`
	List    bool              `help:"List available prompts" short:"l"`
	Get     string            `help:"Get prompt by name" short:"g"`
	Args    map[string]string `help:"Arguments for prompt" short:"a"`
}

func (cmd *PromptsCmd) Run(ctx *CLI) error {
	client, err := mcp.NewClient(cmd.Command[0], cmd.Command[1:], ctx.Debug)
	if err != nil {
		return err
	}
	defer client.Close()

	// Initialize
	if err := client.Initialize(); err != nil {
		return err
	}

	var response *mcp.JSONRPCResponse

	if cmd.List {
		response, err = client.SendRequest("prompts/list", nil)
	} else if cmd.Get != "" {
		params := map[string]interface{}{
			"name": cmd.Get,
		}
		if cmd.Args != nil {
			params["arguments"] = cmd.Args
		}
		response, err = client.SendRequest("prompts/get", params)
	} else {
		return fmt.Errorf("specify --list or --get")
	}

	if err != nil {
		return err
	}

	if response.Error != nil {
		return fmt.Errorf("server error: %s", response.Error.Message)
	}

	// Format output
	output, err := output.FormatJSON(response.Result, ctx.Pretty, ctx.NoColor)
	if err != nil {
		return err
	}
	fmt.Println(output)

	return nil
}

type InteractiveCmd struct {
	Command []string `arg:"" help:"MCP server command and arguments" required:""`
}

func (cmd *InteractiveCmd) Run(ctx *CLI) error {
	client, err := mcp.NewClient(cmd.Command[0], cmd.Command[1:], ctx.Debug)
	if err != nil {
		return err
	}
	defer client.Close()

	// Initialize
	fmt.Println("Initializing MCP connection...")
	if err := client.Initialize(); err != nil {
		return err
	}

	fmt.Println("Connected! Type 'help' for commands, 'exit' to quit.")
	fmt.Println()

	// Setup readline with history
	historyFile := filepath.Join(os.TempDir(), ".mcp_tester_history")
	rl, err := readline.NewEx(&readline.Config{
		Prompt:          "> ",
		HistoryFile:     historyFile,
		AutoComplete:    buildCompleter(),
		InterruptPrompt: "^C",
		EOFPrompt:       "exit",

		HistorySearchFold:   true,
		FuncFilterInputRune: filterInput,
	})
	if err != nil {
		return fmt.Errorf("failed to setup readline: %w", err)
	}
	defer rl.Close()

	// Interactive loop
	for {
		line, err := rl.Readline()
		if err != nil {
			if err == readline.ErrInterrupt {
				if len(line) == 0 {
					fmt.Println("\nUse 'exit' or Ctrl-D to quit")
					continue
				} else {
					continue
				}
			} else if err == io.EOF {
				break
			}
			fmt.Printf("Error reading input: %v\n", err)
			break
		}

		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		if line == "exit" || line == "quit" {
			break
		}

		if line == "help" {
			fmt.Println(`
Available commands:
  list tools                    - List available tools
  list resources                - List available resources
  list prompts                  - List available prompts
  call <tool> <args>            - Call a tool (JSON or key=value pairs)
  read <uri>                    - Read a resource
  get <prompt> <args>           - Get a prompt with args
  raw <json>                    - Send raw JSON-RPC request
  exit                          - Exit interactive mode

Examples:
  call codex prompt="Hello world" sandbox=read-only
  call codex {"prompt":"Hello","sandbox":"read-only"}
  call codex-reply prompt="Continue the conversation"
`)
			continue
		}

		// Parse the command using shellwords
		parsedCmd, err := parser.ParseInteractiveCommand(line)
		if err != nil {
			fmt.Printf("Parse error: %v\n", err)
			continue
		}

		if parsedCmd.Command == "" {
			continue
		}

		var resp *mcp.JSONRPCResponse

		switch parsedCmd.Command {
		case "list":
			if len(parsedCmd.Args) < 1 {
				fmt.Println("Usage: list <tools|resources|prompts>")
				continue
			}
			listType := parsedCmd.Args[0]
			method := fmt.Sprintf("%s/list", listType)
			resp, err = client.SendRequest(method, nil)

		case "call":
			if len(parsedCmd.Args) < 1 {
				fmt.Println("Usage: call <tool> [<json-args> | key=value ...]")
				continue
			}

			// Get tool name
			toolName := parsedCmd.Args[0]

			// Parse remaining arguments
			callCmd := &parser.InteractiveCommand{
				Command: "call",
				Args:    parsedCmd.Args[1:], // Skip the tool name
			}
			args, err := callCmd.ToArguments()
			if err != nil {
				fmt.Printf("Failed to parse arguments: %v\n", err)
				continue
			}

			resp, err = client.SendRequest("tools/call", map[string]interface{}{
				"name":      toolName,
				"arguments": args,
			})

		case "read":
			if len(parsedCmd.Args) < 1 {
				fmt.Println("Usage: read <uri>")
				continue
			}
			uri := parsedCmd.Args[0]
			resp, err = client.SendRequest("resources/read", map[string]string{
				"uri": uri,
			})

		case "get":
			if len(parsedCmd.Args) < 1 {
				fmt.Println("Usage: get <prompt> [args]")
				continue
			}
			// Get prompt name
			promptName := parsedCmd.Args[0]
			params := map[string]interface{}{
				"name": promptName,
			}
			// Parse remaining arguments
			if len(parsedCmd.Args) > 1 {
				getCmd := &parser.InteractiveCommand{
					Command: "get",
					Args:    parsedCmd.Args[1:],
				}
				args, err := getCmd.ToArguments()
				if err != nil {
					fmt.Printf("Failed to parse arguments: %v\n", err)
					continue
				}
				if args != nil {
					params["arguments"] = args
				}
			}
			resp, err = client.SendRequest("prompts/get", params)

		case "raw":
			if len(parsedCmd.Args) < 1 {
				fmt.Println("Usage: raw <json>")
				continue
			}
			// Get JSON string - join all args as they may be space-separated
			jsonStr := strings.Join(parsedCmd.Args, " ")
			var req map[string]interface{}
			if err := json.Unmarshal([]byte(jsonStr), &req); err != nil {
				fmt.Printf("Invalid JSON: %v\n", err)
				continue
			}
			method, ok := req["method"].(string)
			if !ok {
				fmt.Println("Missing 'method' field in JSON")
				continue
			}
			params := req["params"]
			resp, err = client.SendRequest(method, params)

		default:
			fmt.Printf("Unknown command: %s (type 'help' for commands)\n", parsedCmd.Command)
			continue
		}

		if err != nil {
			fmt.Printf("Error: %v\n", err)
			continue
		}

		if resp.Error != nil {
			fmt.Printf("Server error: %s\n", resp.Error.Message)
			continue
		}

		// Format output
		output, err := output.FormatJSON(resp.Result, ctx.Pretty, ctx.NoColor)
		if err != nil {
			fmt.Println(string(resp.Result))
		} else {
			fmt.Println(output)
		}
	}

	return nil
}

type RawCmd struct {
	Command []string `arg:"" help:"MCP server command and arguments" required:""`
	Request string   `help:"JSON-RPC request" short:"r"`
	File    string   `help:"Read request from file" short:"f"`
}

func (cmd *RawCmd) Run(ctx *CLI) error {
	client, err := mcp.NewClient(cmd.Command[0], cmd.Command[1:], ctx.Debug)
	if err != nil {
		return err
	}
	defer client.Close()

	var requestStr string
	if cmd.File != "" {
		data, err := os.ReadFile(cmd.File)
		if err != nil {
			return fmt.Errorf("failed to read file: %w", err)
		}
		requestStr = string(data)
	} else if cmd.Request != "" {
		requestStr = cmd.Request
	} else {
		return fmt.Errorf("specify --request or --file")
	}

	var req map[string]interface{}
	if err := json.Unmarshal([]byte(requestStr), &req); err != nil {
		return fmt.Errorf("invalid JSON: %w", err)
	}

	method := req["method"].(string)
	params := req["params"]

	response, err := client.SendRequest(method, params)
	if err != nil {
		return err
	}

	if response.Error != nil {
		return fmt.Errorf("server error: %s", response.Error.Message)
	}

	// Format output
	output, err := output.FormatJSON(response.Result, ctx.Pretty, ctx.NoColor)
	if err != nil {
		return err
	}
	fmt.Println(output)

	return nil
}

// buildCompleter creates an autocomplete handler for interactive mode
func buildCompleter() *readline.PrefixCompleter {
	return readline.NewPrefixCompleter(
		readline.PcItem("call",
			readline.PcItem("codex"),
			readline.PcItem("codex-reply"),
		),
		readline.PcItem("list",
			readline.PcItem("tools"),
			readline.PcItem("resources"),
			readline.PcItem("prompts"),
		),
		readline.PcItem("read"),
		readline.PcItem("get"),
		readline.PcItem("raw"),
		readline.PcItem("help"),
		readline.PcItem("exit"),
		readline.PcItem("quit"),
	)
}

// filterInput filters input characters
func filterInput(r rune) (rune, bool) {
	switch r {
	// block CtrlZ feature
	case readline.CharCtrlZ:
		return r, false
	}
	return r, true
}

func main() {
	var cli CLI
	ctx := kong.Parse(&cli,
		kong.Name("mcp-tester"),
		kong.Description("MCP Server Testing Tool - Test and interact with stdio MCP servers"),
		kong.UsageOnError(),
		kong.ConfigureHelp(kong.HelpOptions{
			Compact: true,
		}),
	)

	// Setup signal handling
	sigCtx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigChan
		cancel()
	}()

	_ = sigCtx // Use context if needed

	err := ctx.Run(&cli)
	ctx.FatalIfErrorf(err)
}