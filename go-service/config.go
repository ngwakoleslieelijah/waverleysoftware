package main

import "os"

func getNodeBackendURL() string {
	url := os.Getenv("NODE_BACKEND_URL")
	if url == "" {
		return "http://localhost:5007"
	}
	return url
}