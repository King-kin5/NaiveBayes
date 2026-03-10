package main


import (
	"fmt"
	"log"
)

// package main

// import (
// 	"encoding/csv"
// 	"fmt"
// 	"log"
// 	"os"
// 	"strconv"
// )

// func saveToCSV(emails []Email, path string) {
// 	file, err := os.Create(path)
// 	if err != nil {
// 		log.Fatalf("Could not create CSV file: %v", err)
// 	}
// 	defer file.Close()

// 	writer := csv.NewWriter(file)
// 	defer writer.Flush()

// 	// Header row
// 	writer.Write([]string{"subject", "body", "is_spam"})

// 	for _, email := range emails {
// 		writer.Write([]string{
// 			email.Subject,
// 			email.Body,
// 			strconv.FormatBool(email.IsSpam),
// 		})
// 	}

// 	fmt.Printf("\n Saved %d emails to %s\n", len(emails), path)
// }

// func main() {
// 	outputPath := "emails.csv"
// 	maxEmails := 2000

// 	fmt.Println("\n[1/2] Connecting to Gmail...")
// 	srv := GetEmails()

// 	fmt.Printf("\n[2/2] Scraping up to %d emails...\n", maxEmails)
// 	emails := scrapeEmails(srv, maxEmails)

// 	if len(emails) == 0 {
// 		log.Fatal("No emails scraped. Check your Gmail labels and credentials.")
// 	}

// 	saveToCSV(emails, outputPath)

// 	fmt.Println("\n Done! emails.csv is ready for training.")
// }


func main() {
	fmt.Println("[1/3] Loading training data...")
	trainEmails := loadCSV("emails_train.csv")
	if len(trainEmails) == 0 {
		log.Fatal("No training emails found. Check emails_train.csv exists and has data.")
	}
	fmt.Printf(" Loaded %d training emails\n", len(trainEmails))

	fmt.Println("[2/3] Training model...")
	model := train(trainEmails)
	fmt.Printf("      Trained on %d emails | Vocab size: %d | Spam: %d | Ham: %d\n",
		model.TotalMessages, len(model.Vocabulary), model.SpamMessages, model.HamMessages)

	// ── 3. Evaluate on test data ─────────────────────────────────────────────
	fmt.Println("[3/3] Evaluating on test data...")
	testEmails := loadCSV("emails_test.csv")
	if len(testEmails) == 0 {
		log.Fatal("No test emails found. Check emails_test.csv exists and has data.")
	}

	correct := 0
	truePos := 0  // predicted spam,  actually spam
	falsePos := 0 // predicted spam,  actually ham
	falseNeg := 0 // predicted ham,   actually spam

	for _, email := range testEmails {
		predicted := classify(model, email)
		if predicted == email.IsSpam {
			correct++
		}
		if predicted && email.IsSpam {
			truePos++
		}
		if predicted && !email.IsSpam {
			falsePos++
		}
		if !predicted && email.IsSpam {
			falseNeg++
		}
	}

	accuracy := float64(correct) / float64(len(testEmails)) * 100

	precision := 0.0
	if truePos+falsePos > 0 {
		precision = float64(truePos) / float64(truePos+falsePos) * 100
	}

	recall := 0.0
	if truePos+falseNeg > 0 {
		recall = float64(truePos) / float64(truePos+falseNeg) * 100
	}

	fmt.Printf("\n── Results ─────────────────────────────\n")
	fmt.Printf("  Total tested : %d\n", len(testEmails))
	fmt.Printf("  Accuracy     : %.2f%%\n", accuracy)
	fmt.Printf("  Precision    : %.2f%%  (of predicted spam, how many were really spam)\n", precision)
	fmt.Printf("  Recall       : %.2f%%  (of actual spam, how many did we catch)\n", recall)
	fmt.Printf("────────────────────────────────────────\n")

	// ── Quick manual test ────────────────────────────────────────────────────
	testMails := loadCSV("emails_train.csv")
	for _, email := range testMails {
	    result := classify(model, email)
    	status := "CORRECT"
	    if result != email.IsSpam {
           status = "✗ WRONG"
        }
	   fmt.Printf("  Subject   : %q\n", email.Subject)
	    fmt.Printf("  Predicted : SPAM=%v | Actual: SPAM=%v | %s\n", result, email.IsSpam, status)
	}
	
}