package main

import (
	"encoding/csv"
	"math"
	"os"
)

type Model struct {
	TokenSpamCounts map[string]int
	TokenHamCounts  map[string]int
	SpamMessages    int
	HamMessages     int
	TotalMessages   int
	Vocabulary      map[string]bool
}

func train(messages []Email) *Model {
	model := &Model{
		TokenSpamCounts: make(map[string]int),
		TokenHamCounts:  make(map[string]int),
		Vocabulary:      make(map[string]bool),
	}

	for _, message := range messages {
		if message.IsSpam {
			model.SpamMessages++
		} else {
			model.HamMessages++
		}
		model.TotalMessages++
		tokens := tokenize(message.Subject)
        tokens = append(tokens, tokenize(message.Body)...)
		for _, token := range tokens {
			model.Vocabulary[token] = true
			if message.IsSpam {
				model.TokenSpamCounts[token]++
			} else {
				model.TokenHamCounts[token]++
			}
		}
	}

	return model
}
func loadCSV(path string) []Email {
	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	reader := csv.NewReader(f)
	records, err := reader.ReadAll()
	if err != nil {
		panic(err)
	}

	var emails []Email
	for _, row := range records[1:] { 
		emails = append(emails, Email{
			Subject: row[0],
			Body:    row[1],
			IsSpam:  row[3] == "true",
		})
	}
	return emails
}


// P(token | Class) — Laplace smoothed

func tokenProbability(token string, tokenCounts map[string]int, totalWords int, vocabSize int) float64 {
	return float64(tokenCounts[token]+1) / float64(totalWords+vocabSize)
}
func classify(model *Model, email Email) bool {
	vocabSize    := len(model.Vocabulary)
	totalSpam    := 0
	totalHam     := 0
	for _, count := range model.TokenSpamCounts {
		totalSpam += count
	}
	for _, count := range model.TokenHamCounts {
		totalHam += count
	}
	// log priors: log P(Spam) and log P(Ham)
	logPSpam := math.Log(float64(model.SpamMessages) / float64(model.TotalMessages))
	logPHam  := math.Log(float64(model.HamMessages)  / float64(model.TotalMessages))

	// subject x2, body x1
	tokens := tokenize(email.Subject)
    tokens = append(tokens, tokenize(email.Subject)...) 
    tokens = append(tokens, tokenize(email.Body)...)

	// Σ log P(xi | Class)
	for _, token := range tokens {
		logPSpam += math.Log(tokenProbability(token, model.TokenSpamCounts, totalSpam, vocabSize))
		logPHam  += math.Log(tokenProbability(token, model.TokenHamCounts,  totalHam,  vocabSize))
	}

	return logPSpam > logPHam 
}