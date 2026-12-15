package main

import (
	"encoding/json"
	"net/http"
	"strings"

	auth "castillio/auth"
	dbtools "castillio/db_tools"
	logger "castillio/logger"
)

// This function outputs the health of the server
func (c *Castillio) FetchHealth() http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		logger.Info("Fetching Health Status", map[string]any{
			"path": r.URL.Path,
		})
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("All Endpoints are Working"))
	})
}

// This function adds the API Key to the DB
func (c *Castillio) InsertTokenKey() http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		logger.Info("Adding New Token Key", map[string]any{
			"path": r.URL.Path,
		})

		// Unmarshalling the Incoming Object
		obj := r.FormValue("token_key_struct")
		if strings.TrimSpace(obj) == ""{
			logger.Error("No Form Value Provided", map[string]any{
				"obj": obj,
				"path": r.URL.Path,
			})
			http.Error(w, "No Form Value Provided", http.StatusBadRequest)
			return 
		}

		// Now Unmarshalling the Data
		var login_struct auth.InsertKeyStruct
		if err := json.Unmarshal([]byte(obj), &login_struct); err != nil{
			logger.Error("Unable to Unmarshall JSON Object", map[string]any{
				"obj": obj,
				"path": r.URL.Path,
			})
			http.Error(w, "Unable to Unmarshall JSON Object", http.StatusInternalServerError)
			return
		}

		// Verifying Whether Coming Object has a valid Schema
		if err := dbtools.InsertAPIKey(c.ctx, c.db, string(login_struct.Role), login_struct.SubjectID, 
		login_struct.TokenKey, &login_struct.ExpiresAt.Time); err != nil{
			
			logger.Error("Unable to Insert Key Into the Database", map[string]any{
				"err": err,
				"path": r.URL.Path,
			})

			http.Error(w, "Unable to Insert Key Into the Database", http.StatusInternalServerError)
			return
		}
	})
}
