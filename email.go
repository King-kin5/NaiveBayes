package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/gmail/v1"
	"google.golang.org/api/option"
)

type Email struct {
	ID      string
	Subject string
	Body    string
	IsSpam  bool // true = SPAM label, false = HAM
}

func getOrCreateToken(config *oauth2.Config) *oauth2.Token {
	tokenFile := "token.json"

	// Try loading cached token first
	if data, err := os.ReadFile(tokenFile); err == nil {
		var token oauth2.Token
		if json.Unmarshal(data, &token) == nil {
			fmt.Println("Loaded cached OAuth token")
			return &token
		}
	}

	// No cached token — open browser for user login
	authURL := config.AuthCodeURL("state-token", oauth2.AccessTypeOffline)
	fmt.Printf("\n Open this URL in your browser to authorize Gmail access:\n\n%s\n\n", authURL)
	fmt.Print("Paste the authorization code here: ")

	var code string
	fmt.Scan(&code)

	token, err := config.Exchange(context.Background(), code)
	if err != nil {
		log.Fatalf("Token exchange failed: %v", err)
	}

	// Cache the token for future runs
	data, _ := json.Marshal(token)
	os.WriteFile(tokenFile, data, 0600)
	fmt.Println("Token saved to token.json")

	return token
}
func GetEmails() *gmail.Service {
	ctx := context.Background()
	credBytes, err := os.ReadFile("credentials.json")
	if err != nil {
		log.Fatalf("Could not read credentials.json: %v\nDownload it from https://console.cloud.google.com", err)
	}
	// Request read-only access to Gmail
	config, err := google.ConfigFromJSON(credBytes, gmail.GmailReadonlyScope)
	if err != nil {
		log.Fatalf("Failed to parse credentials: %v", err)
	}
	token := getOrCreateToken(config)
	// Build the Gmail API client
	srv, err := gmail.NewService(ctx, option.WithTokenSource(config.TokenSource(ctx, token)))
	if err != nil {
		log.Fatalf("Failed to create Gmail service: %v", err)
	}

	fmt.Println("Gmail API connected successfully")
	return srv
}
