package main

import (
	"fmt"
	"job-hunter/internal/notify"
	"job-hunter/internal/providers"
	"job-hunter/internal/storage"
	"os"
)

func main() {
	db, err := storage.ConnectDB()
	if err != nil {
		fmt.Println("DB Error:", err)
		return
	}

	// Register providers here
	providersList := []providers.Provider{
		providers.RubrikProvider{},
		providers.RipplingProvider{},
	}

	botToken := os.Getenv("TELEGRAM_BOT_TOKEN")
	chatID := os.Getenv("TELEGRAM_CHAT_ID")
	if botToken == "" || chatID == "" {
		fmt.Println("Missing TELEGRAM_BOT_TOKEN or TELEGRAM_CHAT_ID")
		return
	}

	for _, provider := range providersList {

		fmt.Println("Fetching jobs for:", provider.GetCompanyName())

		jobs, err := provider.FetchJobs()
		if err != nil {
			fmt.Println("Fetch Error:", err)
			continue
		}

		var activeJobIDs []string

		for _, job := range jobs {

			if !providers.IsRelevantJob(job.Title) {
				continue
			}

			action, err := storage.SaveJob(db, job)
			if err != nil {
				fmt.Println("Save Error:", err)
				continue
			}

			activeJobIDs = append(activeJobIDs, job.ExternalID)

			fmt.Println(action, ":", job.Title, "(", job.Company, ")")

			if action == "inserted" {
				message := fmt.Sprintf(
					"New Job Found!\n\nCompany: %s\nTitle: %s\nLocation: %s\nLink: %s",
					job.Company,
					job.Title,
					job.Location,
					job.URL,
				)

				err = notify.SendTelegramMessage(botToken, chatID, message)
				if err != nil {
					fmt.Println("Telegram Error:", err)
				}
			}
		}

		// Mark inactive PER provider
		err = storage.MarkMissingJobsInactive(
			db,
			provider.GetCompanyName(),
			activeJobIDs,
		)

		if err != nil {
			fmt.Println("Inactive Marking Error:", err)
		}
	}

	fmt.Println("All providers processed successfully")
}
