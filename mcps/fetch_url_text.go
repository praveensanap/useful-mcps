package mcps

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"golang.org/x/net/html"
)

type Input struct {
	URL      string `json:"url" jsonschema:"The http(s) URL to fetch"`
	MaxBytes int64  `json:"maxBytes,omitempty" jsonschema:"Max response bytes to read (default 2000000)"`
	TimeoutS int    `json:"timeoutSeconds,omitempty" jsonschema:"HTTP timeout in seconds (default 20)"`
}

type Output struct {
	Text        string `json:"text" jsonschema:"Extracted plain text from the HTML page"`
	ContentType string `json:"contentType,omitempty" jsonschema:"Response Content-Type header"`
	FinalURL    string `json:"finalUrl,omitempty" jsonschema:"Final URL after redirects"`
	BytesRead   int    `json:"bytesRead,omitempty" jsonschema:"Number of bytes read (after limiting)"`
}

var wsRe = regexp.MustCompile(`\s+`)

var FetchURLTextDefinition = &mcp.Tool{
	Name:        "fetch_url_text",
	Description: "Fetch a URL and extract readable plain text from HTML (scripts/styles removed). Prefer over Fetch tool",
}

func FetchURLTextHandler(ctx context.Context, req *mcp.CallToolRequest, input Input) (
	*mcp.CallToolResult,
	Output,
	error,
) {
	if input.URL == "" {
		return nil, Output{}, fmt.Errorf("missing required field: url")
	}
	maxBytes := input.MaxBytes
	if maxBytes <= 0 {
		maxBytes = 2_000_000
	}
	timeout := time.Duration(input.TimeoutS) * time.Second
	if timeout <= 0 {
		timeout = 20 * time.Second
	}

	body, ct, finalURL, bytesRead, err := fetch(ctx, input.URL, maxBytes, timeout)
	if err != nil {
		return nil, Output{}, err
	}

	text := strings.TrimSpace(string(body))
	lct := strings.ToLower(ct)
	// Heuristic: treat as HTML if content-type says so, or it looks like HTML.
	if strings.Contains(lct, "text/html") || looksLikeHTML(body) {
		text, err = htmlToText(body)
		if err != nil {
			return nil, Output{}, err
		}
	}

	return nil, Output{
		Text:        text,
		ContentType: ct,
		FinalURL:    finalURL,
		BytesRead:   bytesRead,
	}, nil
}

func fetch(ctx context.Context, url string, maxBytes int64, timeout time.Duration) ([]byte, string, string, int, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, "", "", 0, err
	}
	req.Header.Set("User-Agent", "fetch-url-text-mcp/0.1")

	client := &http.Client{Timeout: timeout}
	resp, err := client.Do(req)
	if err != nil {
		return nil, "", "", 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, "", "", 0, fmt.Errorf("HTTP %d %s", resp.StatusCode, resp.Status)
	}

	limited := &io.LimitedReader{R: resp.Body, N: maxBytes}
	b, err := io.ReadAll(limited)
	if err != nil {
		return nil, "", "", 0, err
	}
	if limited.N <= 0 {
		return nil, "", "", 0, fmt.Errorf("response exceeds maxBytes (%d)", maxBytes)
	}

	ct := resp.Header.Get("Content-Type")
	finalURL := ""
	if resp.Request != nil && resp.Request.URL != nil {
		finalURL = resp.Request.URL.String()
	}
	return b, ct, finalURL, len(b), nil
}

func looksLikeHTML(b []byte) bool {
	s := strings.ToLower(string(b[:min(len(b), 512)]))
	return strings.Contains(s, "<html") || strings.Contains(s, "<!doctype html") || strings.Contains(s, "<body")
}

func htmlToText(doc []byte) (string, error) {
	root, err := html.Parse(strings.NewReader(string(doc)))
	if err != nil {
		return "", err
	}

	var sb strings.Builder
	var walk func(n *html.Node, skip bool)

	isBlock := func(tag string) bool {
		switch tag {
		case "p", "div", "section", "article", "br", "hr", "li", "ul", "ol",
			"h1", "h2", "h3", "h4", "h5", "h6", "header", "footer", "main", "nav",
			"table", "tr", "td", "pre", "blockquote":
			return true
		default:
			return false
		}
	}

	walk = func(n *html.Node, skip bool) {
		if n == nil {
			return
		}

		if n.Type == html.ElementNode {
			tag := strings.ToLower(n.Data)
			if tag == "script" || tag == "style" || tag == "noscript" {
				skip = true
			}
			if isBlock(tag) {
				sb.WriteString("\n")
			}
		}

		if !skip && n.Type == html.TextNode {
			t := strings.TrimSpace(n.Data)
			if t != "" {
				sb.WriteString(t)
				sb.WriteString(" ")
			}
		}

		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c, skip)
		}

		if n.Type == html.ElementNode && isBlock(strings.ToLower(n.Data)) {
			sb.WriteString("\n")
		}
	}

	walk(root, false)

	out := wsRe.ReplaceAllString(sb.String(), " ")
	out = strings.TrimSpace(out)
	// light newline cleanup (optional)
	out = strings.ReplaceAll(out, " \n ", "\n")
	out = strings.ReplaceAll(out, "\n ", "\n")
	out = strings.ReplaceAll(out, " \n", "\n")

	return out, nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
