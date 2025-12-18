package main

import (
	"context"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/praveensanap/useful-mcps/mcps"
	"log"
)

func main() {
	// Create a server with a single tool.
	server := mcp.NewServer(&mcp.Implementation{Name: "useful-mcps", Version: "v0.0.1"}, nil)

	// List of exposed tools
	mcp.AddTool(server, mcps.FetchURLTextDefinition, mcps.FetchURLTextHandler)

	// Run the server over stdin/stdout, until the client disconnects.
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
