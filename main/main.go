package main

import (
	"fmt"
	"os"
	"net/http"

	"castillio/logger"
)

func main() {
	closer, err := logger.Init("app.log", "debug")

	if err != nil {
		fmt.Fprintf(os.Stderr, "logger init failed: %v\n", err)
		os.Exit(1)
	}

	defer closer.Close()
	logger.Debug("Successfully Started MCP Server at Port :8080", nil)
	
	// Creating the MCP Server
	mux_server := http.NewServeMux()
	// Running the Server
	if err := http.ListenAndServe(":8080", mux_server); err != nil{
		logger.Error("Unable to Start MCP Server", map[string]any{
			"error": err,
		})
	}

}
