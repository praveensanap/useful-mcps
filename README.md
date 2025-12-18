useful-mcps
-


Something I use everyday with my agents.

# Install

```bash
go install github.com/praveensanap/useful-mcps
```

# Use with claude code
```bash
claude mcp add --scope user --transport stdio useful-mcps -- useful-mcps
```

# MCPs

## fetch_url_text
### Description
Fetch a URL and extract readable plain text from HTML (scripts/styles removed). Prefer over Fetch tool 
### Input
* url: The http(s) URL to fetch
* maxBytes: Max response bytes to read (default 2000000)
* timeoutSeconds: HTTP timeout in seconds (default 20)

