package auth

import (
	"context"
	"database/sql"
	"errors"
	"time"
	"net/http"
	"strings"

	db "castillio/db_tools"
	dbtools "castillio/db_tools"
	logger "castillio/logger"
)

// Creating Context Reference Key for the Principal Entity
type ctxKey string
const principalKey ctxKey = "principal_key"


// This functions builds the Principal Object
func buildPrincipalObject(rec db.APIKeyDetails) Principal{
	// Adding Given Permission
	perms := make(map[string]bool)
	// role, ok := rec.Role.(string)
	for _, p := range RBAC[Role(rec.Role)]{
		perms[p] = true
	}
	return Principal{
		ID: rec.Subject_ID,
		Role: Role(rec.Role),
		Permissions: perms,
	}
}

// This function fetches principal from Query Context
func FromContext(ctx context.Context) (Principal, bool){
	p, ok := ctx.Value(principalKey).(Principal)
	return p, ok
}

// This is a handler function for authentication
func RequestAuthorization(db *sql.DB) func(http.Handler) http.Handler{
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){

			// First Getting the Auth Header
			auth_header := r.Header.Get("Authorization")
			raw_token, ok := strings.CutPrefix(auth_header, "Bearer")
			
			// Checking if Valid Token Provided
			if !ok || raw_token == ""{
				
				logger.Error("Invalid or No Token Provided", 
				map[string]any{"err": "Invalid or No Token Provided"})
				
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			
			// Verifying Token Exists
			rec, found, err := dbtools.GetKeybyRawToken(r.Context(), db, raw_token)
			
			if err != nil{
				if errors.Is(err, sql.ErrNoRows){
					logger.Error("Unknown: API Key Not Found", map[string]any{"path": r.URL.Path})
					http.Error(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				
				logger.Error("Internal Database Lookup Error", map[string]any{
					"error": err,
					"path": r.URL.Path,
				})

				http.Error(w, "unauthorized", http.StatusInternalServerError)
				return
			}

			// Checking Whether API Key is Revoked OR Not
			if !found || rec.Revoked{
				logger.Warn("API Key Revoked", map[string]any{
					"subject_id": rec.Subject_ID,
					"revoked": rec.Revoked,
				})
				http.Error(w, "forbidden", http.StatusForbidden)
				return
				
			}
			// Checking if API Key IS EXPIRED
			if rec.Expires_at.Valid && time.Now().After(rec.Expires_at.Time){
				logger.Warn("API Key Expired", map[string]any{
					"subject_id": rec.Subject_ID,
					"expires_at": rec.Expires_at,
					"revoked": rec.Revoked,
				})
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}

			// Creating and Putting the Principal Object in Context
			principal := buildPrincipalObject(rec)
			ctx := context.WithValue(r.Context(), principalKey, principal)
			next.ServeHTTP(w, r.WithContext(ctx))

		})
	}
}
// This handler function is used for verifying permission for operations
func RequestPermission(perm string) func(http.Handler) http.Handler{
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Retrieve Principal
			principal, ok := FromContext(r.Context())
			if !ok{
				logger.Warn("Unable to Recognize Prinicipal Entity", map[string]any{
					"path": r.URL.Path,
					"principal": principal,
					"ok": ok,
				})
				http.Error(w, "unautorized", http.StatusUnauthorized)
				return
			}

			// See if permissions are provided for principal
			if !principal.Permissions[perm]{
				logger.Warn("Insufficient Role Permissions", map[string]any{
					"subject_id": principal.ID,
					"role": principal.Role,
					"permissions": principal.Permissions,
					"path": r.URL.Path,
				})
				http.Error(w, "unauthorized", http.StatusForbidden)
				return 
			}

			next.ServeHTTP(w, r)
		})
	}
}
