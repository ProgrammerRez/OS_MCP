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

// This function lists all the access api keys
func (c *Castillio) ListTokenKeys() http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		logger.Info("Fetching List of Row Keys", map[string]any{
			"path": r.URL.Path,
		})

		// Then fetch the API Key Details
		details, err := dbtools.ListRows(c.ctx, c.db)
		if err != nil{
			logger.Error("Unexpected Error Occurred While Fetching API Key Details", map[string]any{
				"path": r.URL.Path,
				"error": err,
			})

			http.Error(w, "Unexpected Error Occurred While Fetching API Key Details", http.StatusInternalServerError)
			return
		}

		// Returning the Response
		data, err := json.Marshal(details)
		if err != nil{
			logger.Error("Unexpected Marshalling Error", map[string]any{
				"path": r.URL.Path,
				"error": err,
			})
			http.Error(w, "Unexpected Marshalling Error", http.StatusInternalServerError)
		}
		
		// Writing the data
		w.WriteHeader(200)
		w.Write(data)
	})
}
