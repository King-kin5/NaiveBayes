# Naive Bayes Spam Classifier — Phase 1

## Prerequisites

### 1. Enable Gmail API
1. Go to https://console.cloud.google.com
2. Create a new project (or select existing)
3. Search for **Gmail API** → Enable it
4. Go to **Credentials** → Create Credentials → **OAuth 2.0 Client ID**
5. Application type: **Desktop App**
6. Download the JSON → rename it to `credentials.json`
7. Place `credentials.json` in the same folder as `main.go`

### 2. Install Go Dependencies
```bash
cd naive_bayes
go mod tidy
```

### 3. Run Phase 1
```bash
go run main.go
```

- First run opens a browser login for Gmail authorization
- Token is cached in `token.json` for future runs
- Fetches up to 1000 emails (500 spam + 500 ham)
- Saves trained model to `naive_bayes_model.json`

## Output Files
| File | Purpose |
|------|---------|
| `credentials.json` | Your Google OAuth credentials (keep secret) |
| `token.json` | Cached auth token (auto-generated) |
| `naive_bayes_model.json` | Trained model — used in Phase 2 |

## What Phase 1 Computes

| Formula Input | What It Is |
|---|---|
| `P(Spam) = TotalSpam / TotalEmails` | Prior probability |
| `P(Ham)  = TotalHam  / TotalEmails` | Prior probability |
| `P(xi\|Spam) = (count+1) / (TotalSpamWords + VocabSize)` | Laplace-smoothed likelihood |
| `P(xi\|Ham)  = (count+1) / (TotalHamWords  + VocabSize)` | Laplace-smoothed likelihood |

## Tuning
- Change `1000` in `scrapeEmails(srv, 1000)` to fetch more emails for better accuracy
- Edit `stopWords` map to add/remove words to ignore
- Adjust minimum word length (currently `len(word) > 2`) in `tokenize()`