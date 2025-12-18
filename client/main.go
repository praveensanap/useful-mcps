package main

import (
	"context"
	"flag"
	"log"
	"os/exec"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	ctx := context.Background()

	var tool = flag.String("tool", "useful-mcps", "tool to use")

	flag.Parse()

	// Create a new client, with no features.
	client := mcp.NewClient(&mcp.Implementation{Name: "mcp-client", Version: "v1.0.0"}, nil)

	// Connect to a server over stdin/stdout.
	transport := &mcp.CommandTransport{Command: exec.Command("useful-mcps")}
	session, err := client.Connect(ctx, transport, nil)
	if err != nil {
		log.Fatal(err)
	}
	defer session.Close()

	// Call a tool on the server.
	params := &mcp.ListToolsParams{}
	res, err := session.ListTools(ctx, params)
	if err != nil {
		log.Fatalf("CallTool failed: %v", err)
	}

	log.Println("List of tools available")
	for i, c := range res.Tools {
		log.Printf("%d. %s\n", i+1, c.Name)
	}

	switch *tool {
	case "fetch_url_text":
		fetchUrlText(session)
	}
}
func fetchUrlText(session *mcp.ClientSession) {
	callParams := &mcp.CallToolParams{
		Name:      "fetch_url_text",
		Arguments: map[string]any{"url": "https://github.com/modelcontextprotocol/go-sdk"},
	}
	callRes, err := session.CallTool(context.Background(), callParams)
	if err != nil {
		log.Fatalf("CallTool failed: %v", err)
	}
	if callRes.IsError {
		log.Fatal("tool failed")
	}
	for _, c := range callRes.Content {
		log.Print(c.(*mcp.TextContent).Text)
	}

}
