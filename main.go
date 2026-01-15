package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/lmf3z/go-mysql-mcp/database"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func main() {

	s := server.NewMCPServer(
		"MCP For MySQL",
		"0.0.1",
		server.WithToolCapabilities(false),
	)

	// add tool
	tool := mcp.NewTool("go-mysql-mcp-get-info-sql",
		mcp.WithDescription("Get Info SQL Tool"),
		mcp.WithString("query",
			mcp.Required(),
			mcp.Description("SQL query to execute"),
		),
	)

	s.AddTool(tool, executeSqlQuery)

	if err := server.ServeStdio(s); err != nil {
		fmt.Printf("Server error: %v", err)
	}

}

func executeSqlQuery(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {

	dbConnection, err := database.NewMySQLConnection()
	if err != nil {
		return mcp.NewToolResultError(err.Error()), err
	}
	defer dbConnection.Close()

	query, err := request.RequireString("query")

	// Execute the query
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// rows, err := dbConnection.QueryContext(ctx, query)
	rows, err := dbConnection.QueryContext(ctx, query)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), err
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return mcp.NewToolResultError(err.Error()), err
	}

	results := []map[string]interface{}{}
	for rows.Next() {
		columnsValues := make([]interface{}, len(columns))
		columnsPointers := make([]interface{}, len(columns))
		for i := range columnsValues {
			columnsPointers[i] = &columnsValues[i]
		}

		if err := rows.Scan(columnsPointers...); err != nil {
			return mcp.NewToolResultError(err.Error()), err
		}

		rowMap := make(map[string]interface{})
		for i, colName := range columns {
			val := columnsValues[i]
			b, ok := val.([]byte)
			if ok {
				rowMap[colName] = string(b)
			} else {
				rowMap[colName] = val
			}
		}
		results = append(results, rowMap)
	}

	jsonData, err := json.Marshal(results)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to marshal results: %v", err)), nil
	}

	return mcp.NewToolResultText(string(jsonData)), nil
}
