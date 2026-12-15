package tests

import (
	"time"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"

	"castillio/logger"
)

const URL_TEMPLATE string = "http://localhost:8080"
var httpClient = &http.Client{
	Timeout: time.Second * 80,
}


// This function will build the POST Form
func buildForm(data map[string]any) (io.Reader, error){
	// Creating the Form
	form := url.Values{}

	// Verifying Parameters
	if len(data) == 0{
		logger.Warn("No Parameters Provided", map[string]any{
			"data": data,
		})
		return strings.NewReader(""), errors.New("No Parameters Provided")
	}

	// Adding Values to the Form
	for key, val :=  range(data){
		switch v := val.(type){
		case string:
			form.Add(key, v)
		default:
			// Parsing into JSON String if not string
			data, err := json.Marshal(v)
			if err != nil{
				logger.Error("Unable to Marshal KV Pair", map[string]any{
					"error": err,
					"k": key,
					"v": v,
				})
				return nil, errors.New("Unable to Marshal KV Pair")
			}
			form.Add(key, string(data))
		}
	}

	return strings.NewReader(form.Encode()), nil
}





func GetEndpoint(endpoint, request, auth_token string, data map[string]any) (any, error){

	logger.Info("Sending Request to Endpoint", map[string]any{
		"endpoint": endpoint,
		"request": request,
	})

	request = strings.ToUpper(strings.TrimSpace(request))

	url_path := URL_TEMPLATE + endpoint

	var (
		req *http.Request
		err error
	)

	// Creating Switch Cases for Both GET and POST

	switch request{
	// First Fetching for a GET Request
	case "GET":
		logger.Debug("Outgoing GET Request", nil)
		
		// Fetching the Response
		req, err = http.NewRequest(http.MethodGet, url_path, nil)
		if err != nil {
			logger.Error("Unable to Build GET Request", map[string]any{
				"error": err,
			})
			return nil, errors.New("Unable to Build GET Request")
		}
		
	case "POST":
		logger.Debug("Outgoing POST Request", nil)
		
		// Sending the POST Request
		form , buildErr := buildForm(data)
		if buildErr != nil{
			logger.Error("Form Building Error", map[string]any{
				"error": buildErr,
			})
			return nil, buildErr
		}
		
		req, err = http.NewRequest(http.MethodPost, url_path, form)
		if err != nil {
			logger.Error("Unable to Build POST Request", map[string]any{
				"error": err,
			})
			return nil, errors.New("Unable to Build POST Request")
		}
		// Setting Content Type
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	default:
		logger.Error("Proper Request Type not Provided", map[string]any{
			"endpoint": endpoint,
			"request": request,
		})

		return nil, errors.New("Proper Request Type not Provided")
	}



	// Setting the Auth Code
	if strings.TrimSpace(auth_token) != ""{
		req.Header.Set("Authorization", "Bearer" + strings.TrimSpace(auth_token))
	}

	// Now Sending the Request
	resp, err := httpClient.Do(req)

	if err != nil{
		logger.Error("Request Failed", map[string]any{
			"endpoint": endpoint,
			"method": request,
			"error": err,
		})
		return nil, errors.New("Request Failed")
	}

	if resp.StatusCode != 200{
		logger.Error("Unexpected Status Code", map[string]any{
			"endpoint": endpoint,
			"status_code": resp.StatusCode,
			"method": request,
			"error": err,
		})
		return nil, errors.New("Unexpected Status Code")
	}

	defer resp.Body.Close()

	
	bytes, err := io.ReadAll(resp.Body)
	if err != nil{
		logger.Error("Body Read Error", map[string]any{
			"body": resp.Body,
			"status_code": resp.StatusCode,
			"error": err,
		})
		
		return nil, errors.New("Body Read Error")
	}
	
	// COndition for nil Output
	if len(bytes) == 0{
		logger.Warn("Nil Output", map[string]any{
			"endpoint": endpoint,
			"body": resp.Body,
			"status_code": resp.StatusCode,
		})

		return nil, nil
	}

	var incomingData any
	if err := json.Unmarshal(bytes, &incomingData); err != nil{
		logger.Error("Unmarshalling Error", map[string]any{
			"endpoint": endpoint,
			"method": request,
			"bytes": bytes,
			"error": err,
		})

		return nil, errors.New("Unmarshalling Error")
	}

	return incomingData, nil
}