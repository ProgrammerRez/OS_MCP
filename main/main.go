package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"castillio/auth"
	dbtools "castillio/db_tools"
	logger "castillio/logger"
)

// This struct will manage the context and db connection
type Castillio struct{
	ctx 	context.Context
	db		*sql.DB
}


func initCastillio(path string) Castillio{
	logger.Info("Initializing Castillio....", nil)
	ctx := context.Background()
	// Initializing Database
	db, err := dbtools.OpenDB(path)
	if err != nil{
		logger.Error("Unable to Initialize Database", map[string]any{
			"error": err,
		})
		os.Exit(1)
	}

	// Initializing Database Schema
	if err := dbtools.InitDBSchema(ctx, db); err != nil{
		logger.Error("Unable to Initialize Database Schema", map[string]any{
			"error": err,
		})
		os.Exit(1)
	}

	// Initializing with Admin Key
	err = dbtools.InsertAPIKey(ctx, db, "admin", "adminI", "admin-1", nil)
	if err != nil{
		if errors.Is(err, dbtools.ErrorDuplicateKey){
			logger.Warn("Admin Key Already Present", map[string]any{
				"subject_id": "admin-I",
			})
		}else{
			logger.Error("Unable to Initialize Admin Credentials", map[string]any{
				"error": err,
			})
			os.Exit(1)
		}
	}

	return Castillio{
		ctx: ctx,
		db: db,
	}
}

func main() {
	// Monitoring for Clean Server Shutdown
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	
	// Initializing Logger
	closer, err := logger.Init("apps.log", "debug")
	
	if err != nil {
		fmt.Fprintf(os.Stderr, "logger init failed: %v\n", err)
		// os.Exit(1)
	}
	
	defer closer.Close()
	
	// Initializing Castillio
	castillio := initCastillio("app.db")
	defer castillio.db.Close()
	
	
	// Creating the MCP Server
	mux_server := http.NewServeMux()


	// Adding Handler Functions to Endpoints on the Server
	
	// 1. Health Endpoint
	mux_server.HandleFunc("GET /health", castillio.FetchHealth().ServeHTTP)

	// 2. InsertKey Endpoint
	mux_server.Handle("POST /insert_key",
		auth.RequestAuthorization(castillio.db)(
			auth.RequestPermission("write")(
				castillio.InsertTokenKey(),
			),
		),
	)
	// 3. List Rows Endpoint
	mux_server.Handle("POST /list_keys",
		auth.RequestAuthorization(castillio.db)(
			auth.RequestPermission("write")(
				castillio.ListTokenKeys(),
			),
		))
	
	// Running the Server
	srv := &http.Server{
		Addr: ":8080",
		Handler: mux_server,
		ReadTimeout: time.Second * 15,
		WriteTimeout: time.Second * 30,
		IdleTimeout: time.Second * 60,
	}
	
	go func(){
		logger.Info("Successfully Started MCP Server at Port :8080", nil)
		if err := srv.ListenAndServe(); err != nil{
			logger.Error("HTTP Error Occurred", map[string]any{
				"error": err,
			})
			stop()
		}
	}()

	<-ctx.Done()

	logger.Info("Shutdown Signal Recieved", nil)

	shutdownCtx, cancel := context.WithTimeout(context.Background(), time.Second * 5)
	defer cancel()
	
	if err := srv.Shutdown(shutdownCtx); err != nil{
		logger.Error("Unexpected Error While Shutting Down the Server", map[string]any{"error": err})
	}
}
