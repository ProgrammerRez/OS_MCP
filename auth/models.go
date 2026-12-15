package auth

import (
	"encoding/json"
	"errors"
	"database/sql"
)

// Constants for the Roles

type Role string

const (
	ADMIN Role = "admin"
	USER Role = "user"
)

// Creating a function for Unmarshalling Validation
func (r *Role) UnmarshallJSON (data []byte) error{
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil{
		return err
	}

	switch raw{
	case string(ADMIN), string(USER):
		*r = Role(raw)
		return nil
	default:
		return errors.New("String Literal Not Found. Please Provide a Proper Role")
	}
}

// This is the login struct for inserting keys
type InsertKeyStruct struct{
	Role 		Role			`json:"role"`
	SubjectID	string			`json:"subject_id"`
	TokenKey	string			`json:"token_key"`
	ExpiresAt	sql.NullTime	`json:"expires_at"`
}

// Access for the Roles
var RBAC = map[Role][]string{
	ADMIN: {"read", "write"},
	USER: {"read"},
}

// This model keeps the data provided by the requesting entity
type Principal struct{
	ID			string
	Role 		Role
	Permissions map[string]bool
}
