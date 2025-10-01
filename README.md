# MCP Tester CLI

A command-line tool for testing and interacting with stdio-based MCP (Model Context Protocol) servers. This tool provides an easy way to explore MCP server capabilities, test tools, and validate implementations.

## Features

- **List capabilities**: Discover available tools, resources, and prompts
- **Call tools**: Execute server tools with JSON arguments
- **Interactive mode**: REPL-style interaction with MCP servers
- **Resource management**: List and read server resources
- **Prompt templates**: List and get prompt templates with arguments
- **Raw JSON-RPC**: Send custom JSON-RPC 2.0 requests
- **Debug mode**: View all request/response traffic
- **Pretty printing**: Format JSON output for readability

## Installation

```bash
# Build from source
go build -o mcp-tester main.go

# Or install globally
go install
```

## Usage

### Basic Commands

#### List Available Tools
```bash
# List all tools from an MCP server
./mcp-tester list npx @modelcontextprotocol/server-filesystem /tmp

# List with debug output to see raw JSON-RPC messages
./mcp-tester -d list npx @modelcontextprotocol/server-filesystem /tmp

# List resources or prompts instead
./mcp-tester list --type resources npx @modelcontextprotocol/server-filesystem /tmp
./mcp-tester list --type prompts npx @modelcontextprotocol/server-prompts
```

#### Call a Tool
```bash
# Call a tool with inline JSON arguments
./mcp-tester call -t read_file -a '{"path":"/tmp/test.txt"}' npx @modelcontextprotocol/server-filesystem /tmp

# Call with arguments from a file
echo '{"path":"/tmp/test.txt"}' > args.json
./mcp-tester call -t read_file -f args.json npx @modelcontextprotocol/server-filesystem /tmp

# Call without arguments
./mcp-tester call -t list_directory npx @modelcontextprotocol/server-filesystem /tmp
```

#### Interactive Mode
```bash
# Start interactive session
./mcp-tester interactive npx @modelcontextprotocol/server-filesystem /tmp

# In interactive mode:
> list tools
> list resources
> call read_file {"path":"/tmp/test.txt"}
> read file:///tmp/test.txt
> help
> exit
```

#### Resources Commands
```bash
# List available resources
./mcp-tester resources --list npx @modelcontextprotocol/server-filesystem /tmp

# Read a specific resource
./mcp-tester resources --read file:///tmp/test.txt npx @modelcontextprotocol/server-filesystem /tmp

# Get resource template
./mcp-tester resources --template file:///tmp/*.txt npx @modelcontextprotocol/server-filesystem /tmp
```

#### Prompts Commands
```bash
# List available prompts
./mcp-tester prompts --list npx @modelcontextprotocol/server-prompts

# Get a prompt with arguments
./mcp-tester prompts --get summarize -a topic=nodejs -a style=brief npx @modelcontextprotocol/server-prompts
```

#### Raw JSON-RPC Requests
```bash
# Send raw request inline
./mcp-tester raw -r '{"jsonrpc":"2.0","method":"tools/list","id":1}' npx @modelcontextprotocol/server-filesystem /tmp

# Send from file
echo '{"jsonrpc":"2.0","method":"tools/list","id":1}' > request.json
./mcp-tester raw -f request.json npx @modelcontextprotocol/server-filesystem /tmp
```

### Options

- `-d, --debug`: Enable debug output (shows all JSON-RPC traffic)
- `-p, --pretty`: Pretty print JSON output (default: true)
- `--help`: Show help for any command

## Example Scripts

### Test All Server Capabilities
```bash
#!/bin/bash
SERVER="npx @modelcontextprotocol/server-filesystem /tmp"

echo "=== Testing MCP Server ==="
echo "1. Initializing..."
./mcp-tester initialize $SERVER

echo "2. Listing tools..."
./mcp-tester list --type tools $SERVER

echo "3. Listing resources..."
./mcp-tester list --type resources $SERVER

echo "4. Listing prompts..."
./mcp-tester list --type prompts $SERVER
```

### Automated Tool Testing
```bash
#!/bin/bash
# Test multiple tools in sequence
SERVER="npx @modelcontextprotocol/server-filesystem /tmp"

# Create test file
echo "Test content" > /tmp/test.txt

# Test read_file tool
./mcp-tester call -t read_file -a '{"path":"/tmp/test.txt"}' $SERVER

# Test list_directory tool
./mcp-tester call -t list_directory -a '{"path":"/tmp"}' $SERVER

# Clean up
rm /tmp/test.txt
```

### Compare Server Implementations
```bash
#!/bin/bash
# Compare two MCP server implementations

echo "=== Server 1 Tools ==="
./mcp-tester list npx @modelcontextprotocol/server-filesystem /tmp | jq '.tools[].name'

echo "=== Server 2 Tools ==="
./mcp-tester list npx @modelcontextprotocol/server-github | jq '.tools[].name'
```

## Integration with jq

The tool outputs JSON, making it perfect for use with `jq`:

```bash
# Get just tool names
./mcp-tester list npx @modelcontextprotocol/server-filesystem /tmp | jq '.tools[].name'

# Get tool descriptions
./mcp-tester list npx @modelcontextprotocol/server-filesystem /tmp | jq '.tools[] | {name, description}'

# Count available tools
./mcp-tester list npx @modelcontextprotocol/server-filesystem /tmp | jq '.tools | length'

# Filter tools by pattern
./mcp-tester list npx @modelcontextprotocol/server-filesystem /tmp | jq '.tools[] | select(.name | contains("read"))'
```

## Common MCP Servers to Test

```bash
# Filesystem server
npx @modelcontextprotocol/server-filesystem /path/to/directory

# GitHub server
npx @modelcontextprotocol/server-github

# Prompts server
npx @modelcontextprotocol/server-prompts

# Git server
npx @modelcontextprotocol/server-git

# PostgreSQL server
npx @modelcontextprotocol/server-postgres postgresql://localhost/mydb

# Slack server
npx @modelcontextprotocol/server-slack
```

## Debugging

Enable debug mode to see all JSON-RPC communication:

```bash
# See full request/response cycle
./mcp-tester -d list npx @modelcontextprotocol/server-filesystem /tmp

# Debug output includes:
# - [REQUEST] outgoing JSON-RPC requests
# - [RESPONSE] incoming JSON-RPC responses
# - [STDERR] server error output
```

## Error Handling

The tool provides clear error messages:

```bash
# Server errors are displayed clearly
./mcp-tester call -t nonexistent_tool npx @modelcontextprotocol/server-filesystem /tmp
# Error: server error: Tool not found

# Invalid JSON is caught
./mcp-tester call -t read_file -a 'invalid json' npx @modelcontextprotocol/server-filesystem /tmp
# Error: failed to parse JSON arguments: ...
```

## Building from Source

```bash
# Clone the repository
git clone <repository-url>
cd mcp-tester-cli

# Install dependencies
go mod tidy

# Build
go build -o mcp-tester main.go

# Run tests
go test ./...
```

## Contributing

Contributions are welcome! Please feel free to submit issues and pull requests.

## License

MIT License - see LICENSE file for details
