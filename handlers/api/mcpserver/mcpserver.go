// Package mcpserver serves Waystation's MCP server. Each tool is an operation from the OpenAPI spec, called in-process with the caller's token, so tools follow the API's scopes, permissions, validation and rate limit.
package mcpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	apidocs "app/resources/api"
	"app/services"
)

const instructions = "Waystation is a CRM. These tools read and change contacts, companies, notes and tasks, and read lists, segments, broadcasts, sequences and reports, as the user who owns the token, with that user's role and permissions. Segments are lists with kind segment. Lists return 25 records by default. To read the next page, pass a response's next_cursor as cursor."

type operation struct {
	tool   *mcp.Tool
	method string
	path   string
	in     map[string]string
	body   bool
}

// Handler returns the MCP endpoint. It panics if the embedded spec can't be turned into tools, so a bad spec fails at boot.
func Handler() http.Handler {
	operations, err := load()
	if err != nil {
		panic(err)
	}

	return mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server {
		server := mcp.NewServer(
			&mcp.Implementation{Name: "waystation", Title: "Waystation", Version: "1.0.0"},
			&mcp.ServerOptions{Instructions: instructions},
		)
		app := services.From(r.Context()).App
		for _, op := range operations {
			server.AddTool(op.tool, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
				return op.call(ctx, app, r, req.Params.Arguments)
			})
		}

		return server
	}, &mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true})
}

type spec struct {
	Paths map[string]map[string]struct {
		Summary     string `json:"summary"`
		Description string `json:"description"`
		Parameters  []struct {
			Name        string         `json:"name"`
			In          string         `json:"in"`
			Description string         `json:"description"`
			Required    bool           `json:"required"`
			Schema      map[string]any `json:"schema"`
		} `json:"parameters"`
		RequestBody *struct {
			Content map[string]struct {
				Schema struct {
					Properties map[string]any `json:"properties"`
					Required   []string       `json:"required"`
				} `json:"schema"`
			} `json:"content"`
		} `json:"requestBody"`
		Security []map[string][]string `json:"security"`
	} `json:"paths"`
}

func load() ([]operation, error) {
	var doc spec
	if err := json.Unmarshal(apidocs.Spec(), &doc); err != nil {
		return nil, fmt.Errorf("reading the OpenAPI spec: %w", err)
	}

	var operations []operation
	names := map[string]string{}
	for path, methods := range doc.Paths {
		for method, source := range methods {
			// The MCP server doesn't delete records.
			if method == "delete" {
				continue
			}

			op := operation{method: strings.ToUpper(method), path: path, in: map[string]string{}}
			properties := map[string]any{}
			var required []string

			for _, param := range source.Parameters {
				schema := param.Schema
				if param.Description != "" {
					schema["description"] = param.Description
				}
				properties[param.Name] = schema
				op.in[param.Name] = param.In
				if param.Required {
					required = append(required, param.Name)
				}
			}

			if source.RequestBody != nil {
				body, ok := source.RequestBody.Content["application/json"]
				if !ok {
					return nil, fmt.Errorf("%s %s has no JSON request body", op.method, path)
				}
				op.body = true
				for name, schema := range body.Schema.Properties {
					if _, taken := properties[name]; taken {
						return nil, fmt.Errorf("%s %s has a body field and a parameter both named %s", op.method, path, name)
					}
					properties[name] = schema
				}
				required = append(required, body.Schema.Required...)
			}

			name := toolName(source.Summary)
			if other, taken := names[name]; taken {
				return nil, fmt.Errorf("%s %s and %s both make the tool %s", op.method, path, other, name)
			}
			names[name] = op.method + " " + path

			schema := map[string]any{"type": "object", "properties": properties}
			if len(required) > 0 {
				sort.Strings(required)
				schema["required"] = required
			}

			op.tool = &mcp.Tool{
				Name:        name,
				Title:       source.Summary,
				Description: describe(source.Summary, source.Description, source.Security),
				InputSchema: schema,
				Annotations: annotations(op.method),
			}
			operations = append(operations, op)
		}
	}

	sort.Slice(operations, func(i, j int) bool { return operations[i].tool.Name < operations[j].tool.Name })

	return operations, nil
}

func toolName(summary string) string {
	words := strings.Fields(strings.ToLower(summary))
	if len(words) > 0 && words[0] == "show" {
		words[0] = "get"
	}

	return strings.Join(words, "_")
}

func describe(summary, description string, security []map[string][]string) string {
	text := summary + "."
	if description != "" {
		text += " " + description
	}
	for _, requirement := range security {
		if scopes := requirement["bearer"]; len(scopes) > 0 {
			text += " Needs the " + strings.Join(scopes, ", ") + " scope."
		}
	}

	return text
}

func annotations(method string) *mcp.ToolAnnotations {
	closed := false
	switch method {
	case http.MethodGet:
		return &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &closed}
	case http.MethodPost:
		return &mcp.ToolAnnotations{DestructiveHint: &closed, OpenWorldHint: &closed}
	default:
		return &mcp.ToolAnnotations{IdempotentHint: true, OpenWorldHint: &closed}
	}
}

func (op operation) call(ctx context.Context, app http.Handler, from *http.Request, arguments json.RawMessage) (*mcp.CallToolResult, error) {
	args := map[string]json.RawMessage{}
	if len(arguments) > 0 {
		if err := json.Unmarshal(arguments, &args); err != nil {
			return failed("The arguments must be a JSON object."), nil
		}
	}

	path := op.path
	query := url.Values{}
	body := map[string]json.RawMessage{}
	for name, value := range args {
		switch op.in[name] {
		case "path":
			path = strings.Replace(path, "{"+name+"}", url.PathEscape(text(value)), 1)
		case "query":
			query.Set(name, text(value))
		default:
			if !op.body {
				return failed(fmt.Sprintf("%s doesn't take a %s argument.", op.tool.Name, name)), nil
			}
			body[name] = value
		}
	}
	for name, in := range op.in {
		if in == "path" && strings.Contains(path, "{"+name+"}") {
			return failed(fmt.Sprintf("%s needs a %s argument.", op.tool.Name, name)), nil
		}
	}
	if len(query) > 0 {
		path += "?" + query.Encode()
	}

	var payload []byte
	if op.body {
		var err error
		if payload, err = json.Marshal(body); err != nil {
			return nil, err
		}
	}

	req, err := http.NewRequestWithContext(ctx, op.method, path, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", from.Header.Get("Authorization"))
	req.Header.Set("Accept", "application/json")
	if op.body {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Host = from.Host
	req.RemoteAddr = from.RemoteAddr

	res := httptest.NewRecorder()
	app.ServeHTTP(res, req)

	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: res.Body.String()}},
		IsError: res.Code >= http.StatusBadRequest,
	}, nil
}

func text(value json.RawMessage) string {
	var s string
	if json.Unmarshal(value, &s) == nil {
		return s
	}

	return string(value)
}

func failed(message string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: message}},
		IsError: true,
	}
}
