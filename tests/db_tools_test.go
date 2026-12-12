package tests

import (
	"context"
	"path/filepath"
	"testing"

	db "castillio/db_tools"
	"castillio/logger"
)

type TestStruct struct {
	Name           string
	Input          any
	ExpectedOutput any
	ExpectedError  bool
}

// This function tests DB initialization
func TestDBInit(t *testing.T) {
	logger.Init("tests.log", "debug")
	logger.Info("Testing DB Initialization", nil)

	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "api_keys.db")
	db_pointer, err := db.OpenDB(path)

	if err != nil {
		logger.Error("Error Occured While Testing Initialization", map[string]any{"error": err})
		t.Errorf("Error Occured While Testing Initialization: %s", err)
		return
	}

	defer db_pointer.Close()
	err = db.InitDBSchema(ctx, db_pointer)
	if err != nil {
		logger.Error("Error Occured While Testing Initialization", map[string]any{"error": err})
		t.Errorf("Error Occured While Testing Initialization: %s", err)
		return
	}

}

// This function tests DB API Key Insertion and Retrieval
func TestInsertionAndRetrieval(t *testing.T) {
	logger.Info("Testing API Key Insertion and Retrieval", nil)

	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "api_keys.db")
	db_pointer, err := db.OpenDB(path)

	if err != nil {
		logger.Error("Error Occured While Testing Initialization", map[string]any{"error": err})
		t.Errorf("Error Occured While Testing Initialization: %s", err)
		return
	}

	defer db_pointer.Close()

	err = db.InitDBSchema(ctx, db_pointer)
	if err != nil {
		logger.Error("Error Occured While Testing Initialization", map[string]any{"error": err})
		t.Errorf("Error Occured While Testing Initialization: %s", err)
		return
	}

	// Inserting Key
	err = db.InsertAPIKey(ctx, db_pointer, "viewer", "mcp_user", "mcp_string_1", nil)
	if err != nil {
		logger.Error("Error Occured While Inserting Initialization", map[string]any{"error": err})
		t.Errorf("Error Occured While Inserting Initialization: %s", err)
		return
	}

	// Retrieving Key
	key, revoked, err := db.GetKeybyRawToken(ctx, db_pointer, "mcp_string_1")

	if err != nil {
		logger.Error("Error Occured While Inserting Initialization", map[string]any{"error": err})
		t.Errorf("Error Occured While Inserting Initialization: %s", err)
		return
	}

	if !revoked {
		logger.Error("API Key Not Found", map[string]any{"record": key})
		t.Fatal("API Key Not Found")
	}

	if key.Revoked {
		logger.Error("API Key Already Revoked", map[string]any{"record": key})
		t.Fatal("API Key Already Revoked")
	}

	// Retrieving List of Keys
	keys_list, err := db.ListRows(ctx, db_pointer)
	if err != nil {
		logger.Error("Error Occured While Inserting Initialization", map[string]any{"error": err})
		t.Errorf("Error Occured While Inserting Initialization: %s", err)
		return
	}

	if len(keys_list) == 0 {
		logger.Error("No Keys Found Error", map[string]any{"key_list": keys_list})
		t.Error("No Keys Found Error")
		return
	}
}
