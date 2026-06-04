package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/lmf3z/go-mysql-mcp/database"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func RegisterAll(s *server.MCPServer) {
	runQuery := mcp.NewTool("run_query",
		mcp.WithDescription("Execute a read-only SQL query (SELECT, SHOW, DESCRIBE, EXPLAIN, WITH)"),
		mcp.WithString("query",
			mcp.Required(),
			mcp.Description("SQL query to execute"),
		),
	)
	s.AddTool(runQuery, handleRunQuery)

	listTables := mcp.NewTool("list_tables",
		mcp.WithDescription("List all tables and views in the current database"),
	)
	s.AddTool(listTables, handleListTables)

	tableSchema := mcp.NewTool("get_table_schema",
		mcp.WithDescription("Get column details, types, primary keys, and foreign keys for a table"),
		mcp.WithString("table_name",
			mcp.Required(),
			mcp.Description("Name of the table"),
		),
	)
	s.AddTool(tableSchema, handleTableSchema)

	tableRelations := mcp.NewTool("get_table_relations",
		mcp.WithDescription("Get foreign key relationships for a specific table"),
		mcp.WithString("table_name",
			mcp.Required(),
			mcp.Description("Name of the table"),
		),
	)
	s.AddTool(tableRelations, handleTableRelations)
}

func handleRunQuery(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	query, err := req.RequireString("query")
	if err != nil {
		return mcp.NewToolResultError("missing required parameter: query"), nil
	}

	result, err := database.ExecuteQuery(ctx, query)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	data, err := json.Marshal(result)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to marshal result: %v", err)), nil
	}

	return mcp.NewToolResultText(string(data)), nil
}

func handleListTables(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	tables, err := database.ListTables(ctx)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	data, err := json.Marshal(tables)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to marshal result: %v", err)), nil
	}

	return mcp.NewToolResultText(string(data)), nil
}

func handleTableSchema(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	tableName, err := req.RequireString("table_name")
	if err != nil {
		return mcp.NewToolResultError("missing required parameter: table_name"), nil
	}

	schema, err := database.GetTableSchema(ctx, tableName)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	data, err := json.Marshal(schema)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to marshal result: %v", err)), nil
	}

	return mcp.NewToolResultText(string(data)), nil
}

func handleTableRelations(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	tableName, err := req.RequireString("table_name")
	if err != nil {
		return mcp.NewToolResultError("missing required parameter: table_name"), nil
	}

	relations, err := database.GetTableRelations(ctx, tableName)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	data, err := json.Marshal(relations)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to marshal result: %v", err)), nil
	}

	return mcp.NewToolResultText(string(data)), nil
}
