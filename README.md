## Config MCP Client

mcp.json

```go

go build
```

## VSCode

```json
{
  "servers": {
    "go-mysql-mcp": {
      "command": "/absolute/path/to/mcp/server/go-mysql-mcp",
      "args": [],
      "env": {
        "USER_DATABASE": "user",
        "PASSWORD_DATABASE": "password",
        "HOST_DATABASE": "host",
        "PORT_DATABASE": "post",
        "NAME_DATABASE": "database"
      },
      "type": "stdio"
    }
  },
  "inputs": []
}
```

## Opencode

```json
{
  "mcp": {
    "go-mysql-mcp": {
      "type": "local",
      "command": ["/absolute/path/to/mcp/server/go-mysql-mcp"],
      "args": [],
      "environment": {
        "USER_DATABASE": "user",
        "PASSWORD_DATABASE": "password",
        "HOST_DATABASE": "host",
        "PORT_DATABASE": "post",
        "NAME_DATABASE": "database"
      },
      "enabled": true
    }
  }
}
```
