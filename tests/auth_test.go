package tests

import (
	"database/sql"
	"encoding/json"
	"reflect"
	"testing"
	"time"

	auth "castillio/auth"
	dbtools "castillio/db_tools"
	"castillio/logger"
)

// Testing Struct for Evaluating the Results
type TestingStruct struct{
	Name 			string
	Endpoint 		string
	Request			string
	Input 			map[string]any
	AuthToken		string
	ExpectedOutput	any
	ExpectedType	reflect.Type
	ExpectedError	bool
}

// This function tests the db Auth Functions
func TestAuthFunctions(t *testing.T){
	
	logger.Init("auth_test.log", "debug")
	logger.Info("Started Testing Auth Functions", nil)


	tests := []TestingStruct{
		{
			Name: "Working Part 1",
			Endpoint: "/insert_key",
			Request: "POST",
			Input: map[string]any{"token_key_struct": 
				auth.InsertKeyStruct{
					Role: "user",
					SubjectID: "user1",
					TokenKey: "user1-key",
					ExpiresAt: sql.NullTime{Valid: false},
				}},
			AuthToken: "admin-1",
			ExpectedOutput: nil,
			ExpectedType: nil,
			ExpectedError: false,

		},

				{
			Name: "Duplicate",
			Endpoint: "/insert_key",
			Request: "POST",
			Input: map[string]any{"token_key_struct": 
				auth.InsertKeyStruct{
					Role: "user",
					SubjectID: "user1",
					TokenKey: "user1-key",
					ExpiresAt: sql.NullTime{Valid: false},
				}},
			AuthToken: "admin-1",
			ExpectedOutput: nil,
			ExpectedType: nil,
			ExpectedError: true,

		},

		{
			Name: "Error Test No Admin Permissions",
			Endpoint: "/insert_key",
			Request: "POST",
			Input: map[string]any{"token_key_struct": 
				auth.InsertKeyStruct{
					Role: "user2",
					SubjectID: "user2",
					TokenKey: "user2-key",
					ExpiresAt: sql.NullTime{Valid: false},
				}},
			AuthToken: "user1",
			ExpectedOutput: nil,
			ExpectedType: nil,
			ExpectedError: true,
		},

		{
			Name: "Error Test No Admin Permissions + Time Test",
			Endpoint: "/insert_key",
			Request: "POST",
			Input: map[string]any{"token_key_struct": 
				auth.InsertKeyStruct{
					Role: "user2",
					SubjectID: "user2",
					TokenKey: "user2-key",
					ExpiresAt: sql.NullTime{
						Time: time.Date(2027, time.March, 25, 16, 26, 0, 0, time.Local),
						Valid: true},
				}},
			AuthToken: "user1",
			ExpectedOutput: nil,
			ExpectedType: nil,
			ExpectedError: true,
		},

		{
			Name: "List Keys Test",
			Endpoint: "/list_keys",
			Request: "POST",
			Input:nil,
			AuthToken: "admin-1",
			ExpectedOutput: nil,
			ExpectedType: reflect.TypeOf([]dbtools.APIKeyDetails{}),
			ExpectedError: false,
		},


		{
			Name: "Error List Keys Auth Test",
			Endpoint: "/list_keys",
			Request: "POST",
			Input:nil,
			AuthToken: "user-1",
			ExpectedOutput: nil,
			ExpectedType: nil,
			ExpectedError: true,
		},

		{
			Name: "Error List Keys Permission Test",
			Endpoint: "/list_keys",
			Request: "POST",
			Input:nil,
			AuthToken: "user1-key",
			ExpectedOutput: nil,
			ExpectedType: nil,
			ExpectedError: true,
		},

	}

	runTests(t, tests)

}


// This function runs the tests
func runTests(t *testing.T, tests []TestingStruct){
	for _, test := range(tests){
		t.Run(test.Name, func(t *testing.T){
			
			logger.Info("Running New Test", map[string]any{
				"name": test.Name,
			})
			// Sending the Payload
			data, err := GetEndpoint(test.Endpoint, test.Request, test.AuthToken, test.Input)
			

			// Checking for Expected Error
			if test.ExpectedError{
				if err == nil{
					logger.Error("Expected was expected but didn't happend", map[string]any{
						"name": test.Name,
						"error": nil,
					})
					t.Fatal("Expected was expected but didn't happend")
				}
				
				return
			}

			// Checking for Unexpected Error
			if err != nil{
				logger.Error("Unexpected Error Occurred", map[string]any{
					"name": test.Name,
					"error": err,
				})
				t.Fatal("Unexpected Error Occurred")
			} 
		

			// Checking for Expected Output
			if test.ExpectedOutput != nil{
				json_bytes, err := json.Marshal(data)
				if err != nil{
					logger.Error("Marshalling Error", map[string]any{
						"name": test.Name,
						"error": err,
					})
					return
				}

				target_type := reflect.TypeOf(test.ExpectedOutput)
				val := reflect.New(target_type)

				if json.Unmarshal(json_bytes, val.Interface()) == nil{
					data = val.Elem().Interface()
				}

				if !reflect.DeepEqual(data, test.ExpectedOutput){
					logger.Error("Result Mismatch", map[string]any{
						"name": test.Name,
						"got": data,
						"expected": test.ExpectedOutput,
					})
					t.Fatal("Result Mismatch")
				}
			}

			// Checking for Expected Type
			if test.ExpectedType != nil{

				var converted any
				if data != nil{
					jsonbytes, err := json.Marshal(data)
					if err != nil{
						logger.Error("Marshalling Error", map[string]any{
							"name": test.Name,
							"error": err,
						})
						t.Fatal("Marshalling Error")
					}
					val := reflect.New(test.ExpectedType)
					if err := json.Unmarshal(jsonbytes, val.Interface());err != nil{
						logger.Error("Unmarshalling Error", map[string]any{
							"name": test.Name,
							"expected": test.ExpectedType,
							"error": err,
						})
						t.Fatal("Unmarshalling Error")
					}
					converted = val.Elem().Interface()
				}

				actual_type := reflect.TypeOf(converted)
				if actual_type != test.ExpectedType{
					logger.Error("Type Mismatch", map[string]any{
						"name": test.Name,
						"expected": test.ExpectedType,
						"got": actual_type,
					})
					t.Fatal("Type Mismatch")
				}
			}
		})
	}
}