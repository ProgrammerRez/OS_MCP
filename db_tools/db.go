package dbtools

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	_ "modernc.org/sqlite"

	"castillio/logger"
)

// Creating a struct for API Record

type APIKeyDetails struct {
	ID         int			`json:"id"`
	KeyHash    string		`json:"key_hash"`
	Revoked    bool			`json:"revoked"`
	Role       string		`json:"role"`
	Subject_ID string		`json:"subject_id"`
	Expires_at sql.NullTime	`json:"expires_at"`
}


// Custom Error for Duplicate Keys
var ErrorDuplicateKey error = errors.New("duplicate-key")

// This function will encode the token strings
func encodeTokenString(token string) string {
	sum := sha256.Sum256([]byte(token))
	logger.Debug("Encoding Token String", nil)
	return hex.EncodeToString(sum[:])
}

// This function creates the Database based on the Path
func OpenDB(path string) (*sql.DB, error) {
	logger.Info("Creating Database....", nil)

	// Creating the Database
	dsn := fmt.Sprintf("file:%s?_pragma=busy_timeout(5000)&_pragma_journal_mode(WAL)", path)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		logger.Error("Error Occurred While Creating Database", map[string]any{"err": err})
		return nil, err
	}

	// Pinging the Databse
	db.SetMaxOpenConns(20)
	if err := db.Ping(); err != nil {
		logger.Error("Unexpected Error Occurred While Pinging Database", map[string]any{"error": err})
		if close_err := db.Close(); close_err != nil {
			logger.Error("Unexpected Error Occured WHile Closing the Database", map[string]any{"close_error": close_err})
		}
		return nil, err
	}
	return db, nil
}

// This function initializes the schema
func InitDBSchema(ctx context.Context, db *sql.DB) error {
	logger.Info("Initializing Schema for Database", nil)

	const schema_query = `
	CREATE TABLE IF NOT EXISTS api_keys(
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		key_hash TEXT NOT NULL UNIQUE,
		subject_id TEXT NOT NULL,
		role TEXT NOT NULL, 
		revoked INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		expires_at DATETIME NULL
	)
	`
	_, err := db.ExecContext(ctx, schema_query)
	if err != nil {
		logger.Error("Unexpected Error Occurred during Schema Initialization", map[string]any{"error": err})
		return err
	}
	return nil
}

// This function inserts a new API Key
func InsertAPIKey(ctx context.Context,
	db *sql.DB,
	role, subject_id, token_string string, expires_at *time.Time) error {

	logger.Debug("Inserting API Key into Key Store Database", nil)
	const query = `INSERT INTO api_keys(key_hash, role, subject_id, expires_at)
	VALUES(?, ?, ?, ?)`

	_, err := db.ExecContext(ctx, query, encodeTokenString(token_string), role, subject_id, expires_at)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed"){
			logger.Error("Unique Constraint Failed", nil)
			return fmt.Errorf("%w: %v", ErrorDuplicateKey, err)
		}
		logger.Error("Unexpected Error Occurred When Adding API Key", map[string]any{"error": err})
		return err
	}
	return nil
}

// This function retrieves key by raw token
func GetKeybyRawToken(ctx context.Context, db *sql.DB, token_string string) (APIKeyDetails, bool, error) {

	logger.Info("Retrieving API Key Details", nil)

	const query = `SELECT id, key_hash, subject_id, role, revoked, expires_at
	FROM api_keys
	WHERE key_hash = ?
	`

	var rec APIKeyDetails
	var revokedInt int

	err := db.QueryRowContext(ctx, query, encodeTokenString(token_string)).Scan(
		&rec.ID,
		&rec.KeyHash,
		&rec.Subject_ID,
		&rec.Role,
		&revokedInt,
		&rec.Expires_at,
	)

	if errors.Is(err, sql.ErrNoRows) {
		logger.Error("No SQL Rows Found for the API Key", map[string]any{"error": err})
		return APIKeyDetails{}, false, err
	}
	if err != nil {
		logger.Error("Unexpected Error Occcured while Fetching Raw Token", map[string]any{"error": err})
		return APIKeyDetails{}, false, err
	}

	rec.Revoked = revokedInt != 0

	return rec, true, nil
}

// Query Multiple Rows
func ListRows(ctx context.Context, db *sql.DB) ([]APIKeyDetails, error) {
	logger.Info("Fetching Multple Rows", nil)

	const query = `
	SELECT id, key_hash, subject_id, role, revoked, expires_at
	FROM api_keys
	ORDER BY id ASC
	`

	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		logger.Error("Unexpected Error when Fetching Multiple Rows", map[string]any{"error": err})
		return nil, err
	}

	defer rows.Close()

	var out []APIKeyDetails
	for rows.Next() {
		var rec APIKeyDetails
		var revokedInt int

		if err := rows.Scan(&rec.ID, &rec.KeyHash, &rec.Subject_ID, &rec.Role, &revokedInt, &rec.Expires_at); err != nil {
			logger.Error("Unexpected Error Occurred While Scanning Rows", map[string]any{"error": err})
			return nil, err
		}
		rec.Revoked = revokedInt != 0
		out = append(out, rec)
	}
	if err := rows.Err(); err != nil {
		logger.Error("Error After Scanning Rows", map[string]any{"error": err})
		return nil, err
	}
	return out, nil
}
