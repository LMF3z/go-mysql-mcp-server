package main

import (
	"fmt"

	"github.com/lmf3z/go-mysql-mcp/tools"
	"github.com/mark3labs/mcp-go/server"
)

func main() {
	s := server.NewMCPServer(
		"MCP For MySQL",
		"0.0.1",
		server.WithToolCapabilities(false),
	)

	tools.RegisterAll(s)

	if err := server.ServeStdio(s); err != nil {
		fmt.Printf("Server error: %v", err)
	}
}
