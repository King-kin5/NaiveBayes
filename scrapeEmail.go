package main

import (
	"encoding/base64"
	"fmt"
	"log"

	"google.golang.org/api/gmail/v1"
)

func countByClass(emails []Email, isSpam bool) int {
	count := 0
	for _, email := range emails {
		if email.IsSpam == isSpam {
			count++
		}
	}
	return count
}

func extractBody(payload *gmail.MessagePart) string {
	// Direct plain text part
	if payload.MimeType == "text/plain" && payload.Body.Data != "" {
		decoded, err := base64.URLEncoding.DecodeString(payload.Body.Data)
		if err == nil {
			return string(decoded)
		}
	}

	for _, part := range payload.Parts {
		if text := extractBody(part); text != "" {
			return text
		}
	}

	return ""
}
func fetchEmailContent(srv *gmail.Service, msgID string, isSpam bool) *Email {
	msg, err := srv.Users.Messages.Get("me", msgID).Format("full").Do()
	if err != nil {
		log.Printf("Could not fetch message %s: %v", msgID, err)
		return nil
	}

	email := &Email{IsSpam: isSpam}
	email.ID = msgID

	// Extract Subject from headers
	for _, header := range msg.Payload.Headers {
		if header.Name == "Subject" {
			email.Subject = header.Value
			break
		}
	}
	// Extract body text (prefer plain text over HTML)
	email.Body = extractBody(msg.Payload)
	return email
}
func fetchByLabel(srv *gmail.Service, label string, isSpam bool, limit int) []Email {
	var emails []Email
	pageToken := ""

	for len(emails) < limit {
		// Build list request with pagination
		req := srv.Users.Messages.List("me").LabelIds(label).MaxResults(50)
		if pageToken != "" {
			req = req.PageToken(pageToken)
		}

		resp, err := req.Do()
		if err != nil {
			log.Printf("Failed to list messages for label %s: %v", label, err)
			break
		}

		// Fetch full content of each message
		for _, msg := range resp.Messages {
			if len(emails) >= limit {
				break
			}
			email := fetchEmailContent(srv, msg.Id, isSpam)
			if email != nil {
				emails = append(emails, *email)
			}
		}
		// Follow pagination
		if resp.NextPageToken == "" {
			break
		}
		pageToken = resp.NextPageToken
	}
	return emails
}
func scrapeEmails(srv *gmail.Service, maxEmails int) []Email {
	emailMap := make(map[string]Email)

	// Define which Gmail label maps to which class
	labelJobs := []struct {
		label  string
		isSpam bool
	}{
		{"SPAM", true},   // Fetch spam emails
		{"INBOX", false}, // Fetch ham emails
	}

	for _, job := range labelJobs {
		fmt.Printf("\n Fetching emails with label: %s\n", job.label)
		fetched := fetchByLabel(srv, job.label, job.isSpam, maxEmails/2)
		for _, email := range fetched {
			emailMap[email.ID] = email
		}
		fmt.Printf("   → Fetched %d emails\n", len(fetched))
	}

	// Convert map to slice
	emails := make([]Email, 0, len(emailMap))
	for _, email := range emailMap {
		emails = append(emails, email)
	}

	fmt.Printf("\n Total unique emails scraped: %d (Spam: %d, Ham: %d)\n",
		len(emails),
		countByClass(emails, true),
		countByClass(emails, false),
	)

	return emails
}
