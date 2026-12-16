# MCP server

Waystation serves a remote MCP server at `/api/v1/mcp`. MCP clients such as Claude and IDE agents use it to read and change CRM data as the user who owns the token.

## Connecting a client

The server authenticates with the same personal access tokens as the [API](api.md#authentication). Send the token as a bearer token.

Claude Code:

```bash
claude mcp add --transport http waystation http://localhost:8000/api/v1/mcp --header "Authorization: Bearer wst_dev_admin_token_do_not_use_in_production"
```

Clients configured with JSON take the URL and an `Authorization` header:

```json
{
  "mcpServers": {
    "waystation": {
      "url": "http://localhost:8000/api/v1/mcp",
      "headers": { "Authorization": "Bearer wst_..." }
    }
  }
}
```

OAuth sign-in for MCP clients comes with the API tokens and consent screens.

## Tools

Each tool is one operation from the [OpenAPI spec](api.md#spec-and-collections), so the tools change whenever the API does. A tool is named after its operation's summary, with "Show" read as "get": `list_contacts`, `get_contact`, `create_contact`, `update_contact`, `create_contact_note`, `get_me` and so on. Its arguments are the operation's path parameters, query parameters and body fields, side by side.

A tool call runs the API request in-process with the caller's token. It gets the same scopes, role permissions, validation and rate limit as the API. Each tool's description names the scope it needs. A failed request, such as a missing scope or a validation error, comes back as a tool error whose text is the API's JSON error.

The server leaves out every delete operation. It can't send broadcasts, start drip campaigns or enroll contacts in sequences.

## Transport

The server uses streamable HTTP in stateless mode with JSON responses. It doesn't keep sessions, so each request is authenticated on its own and any server can answer it.
