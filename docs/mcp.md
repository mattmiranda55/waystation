# MCP server

Waystation serves a remote MCP server at `/api/v1/mcp`. MCP clients such as Claude and IDE agents use it to read and change CRM data as the user who owns the token.

## Connecting a client

Most clients connect with OAuth. Give the client the server URL, and it opens Waystation in the browser to sign in and ask for access:

```bash
claude mcp add --transport http waystation http://localhost:8000/api/v1/mcp
```

The person signs in as usual, then sees which scopes the client asked for and where it returns them to. Once they allow it, the app shows under Connected apps on their Account page, where they can revoke it.

### How OAuth works here

Waystation runs its own OAuth 2.1 authorization server and follows the MCP authorization spec of 2026-07-28:

- A request without a token gets a 401 whose `WWW-Authenticate` header points at `/.well-known/oauth-protected-resource/api/v1/mcp`. That document names Waystation as the authorization server, and `/.well-known/oauth-authorization-server` lists its endpoints.
- A client identifies itself with the https URL of a client metadata document, which Waystation fetches and caches for an hour, or registers itself at `/oauth/register` (RFC 7591). Every client is public: it uses PKCE with S256 and no client secret.
- Redirect URIs can be https, http on `localhost`, `127.0.0.1` or `::1` (with any port), or a desktop app's custom scheme such as `cursor://`.
- The client gets the scopes it asks for. A client that names none gets every scope. The `resource` parameter, when sent, must name the MCP server, the API or the app.
- Access tokens last 1 hour and work on the REST API as well as the MCP server. Refresh tokens rotate on every use and last 90 days. Using a code or a refresh token twice ends the connection.
- The authorization response carries `iss` (RFC 9207). Clients can revoke their own tokens at `/oauth/revoke`.

### With a personal access token

Scripts and clients without OAuth use the same personal access tokens as the [API](api.md#authentication). Send the token as a bearer token:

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

## Tools

Each tool is one operation from the [OpenAPI spec](api.md#spec-and-collections), so the tools change whenever the API does. A tool is named after its operation's summary, with "Show" read as "get": `list_contacts`, `get_contact`, `create_contact`, `update_contact`, `create_contact_note`, `get_me` and so on. Its arguments are the operation's path parameters, query parameters and body fields, side by side.

A tool call runs the API request in-process with the caller's token. It gets the same scopes, role permissions, validation and rate limit as the API. Each tool's description names the scope it needs. A failed request, such as a missing scope or a validation error, comes back as a tool error whose text is the API's JSON error.

The server leaves out every delete operation. It can't send broadcasts, start drip campaigns or enroll contacts in sequences.

## Transport

The server uses streamable HTTP in stateless mode with JSON responses. It doesn't keep sessions, so each request is authenticated on its own and any server can answer it.
