package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type APIClient struct {
	baseURL      string
	httpClient   *http.Client
	accessToken  string
	refreshToken string
	csrfToken    string
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	RoleID   int    `json:"roleId"`
}

type StudentResponse struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedDt time.Time `json:"created_dt"`
	// Add other fields as needed
}

func NewAPIClient(baseURL string) *APIClient {
	return &APIClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: time.Second * 10,
		},
	}
}

func (c *APIClient) Login(username, password string) error {
	loginURL := fmt.Sprintf("%s/api/v1/auth/login", c.baseURL)
	
	loginData := LoginRequest{
		Username: username,
		Password: password,
	}
	
	jsonData, err := json.Marshal(loginData)
	if err != nil {
		return fmt.Errorf("error marshaling login data: %w", err)
	}

	req, err := http.NewRequest("POST", loginURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("error creating login request: %w", err)
	}

	// Set headers for login
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Origin", "http://localhost:5007") // Changed to match backend URL

	// Debug logging
	fmt.Printf("Making login request to: %s\n", loginURL)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("error making login request: %w", err)
	}
	defer resp.Body.Close()

	// Debug logging
	fmt.Printf("Login Response Status: %s\n", resp.Status)
	fmt.Printf("Login Response Headers: %+v\n", resp.Header)

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("login failed with status %d: %s", resp.StatusCode, string(body))
	}

	// Extract tokens from cookies
	for _, cookie := range resp.Cookies() {
		switch cookie.Name {
		case "accessToken":
			c.accessToken = cookie.Value
		case "refreshToken":
			c.refreshToken = cookie.Value
		case "csrfToken":
			c.csrfToken = cookie.Value
		}
	}

	// Debug logging
	fmt.Printf("Received Access Token: %s\n", c.accessToken)
	fmt.Printf("Received CSRF Token: %s\n", c.csrfToken)

	return nil
}

func (c *APIClient) SetTokens(accessToken, refreshToken, csrfToken string) {
	c.accessToken = accessToken
	c.refreshToken = refreshToken
	c.csrfToken = csrfToken
}

func (c *APIClient) GetStudent(id int) (*StudentResponse, error) {
	url := fmt.Sprintf("%s/api/v1/students/%d", c.baseURL, id)
	
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}
	
	// Debug logging
	fmt.Printf("Making request to: %s\n", url)
	fmt.Printf("Access Token: %s\n", c.accessToken)
	fmt.Printf("Refresh Token: %s\n", c.refreshToken)
	fmt.Printf("CSRF Token: %s\n", c.csrfToken)

	// Set headers based on the observed request format
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-csrf-token", c.csrfToken)
	req.Header.Set("Origin", "http://localhost:8080")
	req.Header.Set("Referer", "http://localhost:8080/")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("Connection", "keep-alive")
	req.Header.Set("sec-fetch-site", "same-site")
	
	// Set cookies with specific attributes
	req.AddCookie(&http.Cookie{
		Name:     "accessToken",
		Value:    c.accessToken,
		Path:     "/",
		SameSite: http.SameSiteLaxMode,
		Secure:   false,
		HttpOnly: true,
	})
	req.AddCookie(&http.Cookie{
		Name:     "refreshToken",
		Value:    c.refreshToken,
		Path:     "/",
		SameSite: http.SameSiteLaxMode,
		Secure:   false,
		HttpOnly: true,
	})
	req.AddCookie(&http.Cookie{
		Name:     "csrfToken",
		Value:    c.csrfToken,
		Path:     "/",
		SameSite: http.SameSiteLaxMode,
		Secure:   false,
		HttpOnly: false,
	})

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error making request: %w", err)
	}
	defer resp.Body.Close()

	// Debug logging for response
	fmt.Printf("Response Status: %s\n", resp.Status)
	fmt.Printf("Response Headers: %+v\n", resp.Header)

	if resp.StatusCode != http.StatusOK {
		// Read and log error response body
		body, _ := io.ReadAll(resp.Body)
		fmt.Printf("Error Response Body: %s\n", string(body))
		return nil, fmt.Errorf("API returned status code %d", resp.StatusCode)
	}

	var student StudentResponse
	if err := json.NewDecoder(resp.Body).Decode(&student); err != nil {
		return nil, fmt.Errorf("error decoding response: %w", err)
	}

	return &student, nil
}
