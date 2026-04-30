package providers

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type RipplingProvider struct{}

func (p RipplingProvider) FetchJobs() ([]Job, error) {
	return FetchRipplingJobs()
}

func (p RipplingProvider) GetCompanyName() string {
	return "Rippling"
}

// Step 1: Build ID response
type buildIDResponse struct {
	BuildID string `json:"buildId"`
}

// Step 2: Jobs JSON structure (from Next.js)
type ripplingResponse struct {
	PageProps struct {
		Jobs struct {
			Items []struct {
				ID   string `json:"id"`
				Name string `json:"name"`
				URL  string `json:"url"`

				Department struct {
					Name string `json:"name"`
				} `json:"department"`

				Locations []struct {
					Name string `json:"name"`
				} `json:"locations"`
			} `json:"items"`
		} `json:"jobs"`
	} `json:"pageProps"`
}

// FetchRipplingJobs fetches jobs from Rippling careers page
func FetchRipplingJobs() ([]Job, error) {

	// -------------------------
	// STEP 1: Get Build ID
	// -------------------------
	buildIDURL := "https://www.rippling.com/api/www-vercel-get-build-id"

	resp, err := http.Get(buildIDURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var buildResp buildIDResponse
	err = json.NewDecoder(resp.Body).Decode(&buildResp)
	if err != nil {
		return nil, err
	}

	if buildResp.BuildID == "" {
		return nil, fmt.Errorf("failed to get build ID")
	}

	// -------------------------
	// STEP 2: Fetch jobs JSON
	// -------------------------
	jobsURL := fmt.Sprintf(
		"https://www.rippling.com/_next/data/%s/en-US/careers/open-roles.json",
		buildResp.BuildID,
	)

	resp2, err := http.Get(jobsURL)
	if err != nil {
		return nil, err
	}
	defer resp2.Body.Close()

	var data ripplingResponse
	err = json.NewDecoder(resp2.Body).Decode(&data)
	if err != nil {
		return nil, err
	}

	// -------------------------
	// STEP 3: Map to internal Job model
	// -------------------------
	var jobs []Job

	for _, apiJob := range data.PageProps.Jobs.Items {

		location := ""
		if len(apiJob.Locations) > 0 {
			location = apiJob.Locations[0].Name
		}

		job := Job{
			ExternalID: apiJob.ID,
			Company:    "Rippling",

			Title:    apiJob.Name,
			Location: location,
			URL:      apiJob.URL,
		}

		jobs = append(jobs, job)
	}

	return jobs, nil
}
