package providers

import (
	"encoding/json"
	"net/http"
	"strings"
	"fmt"
)

type RubrikProvider struct{}

func (p RubrikProvider) FetchJobs() ([]Job, error) {
	return FetchRubrikJobs()
}

func (p RubrikProvider) GetCompanyName() string {
	return "Rubrik"
}

type greenhouseResponse struct {
	Jobs []struct {
		Title       string `json:"title"`
		AbsoluteURL string `json:"absolute_url"`

		Location struct {
			Name string `json:"name"`
		} `json:"location"`
	} `json:"jobs"`
}

func extractExternalID(url string) string {
	parts := strings.Split(url, "gh_jid=")
	if len(parts) < 2 {
		return ""
	}
	return parts[1]
}

func FetchRubrikJobs() ([]Job, error) {
	url := "https://boards-api.greenhouse.io/v1/boards/rubrik/jobs"

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var data greenhouseResponse

	err = json.NewDecoder(resp.Body).Decode(&data)
	if err != nil {
		return nil, err
	}

	var jobs []Job

    for _, job := range data.Jobs {
    	newJob := Job{
    		ExternalID: extractExternalID(job.AbsoluteURL),
    		Company:    "Rubrik",
    
    		Title:    job.Title,
    		Location: job.Location.Name,
    		URL:      job.AbsoluteURL,
    	}
    
		if newJob.ExternalID == "" {
			fmt.Println("Couldn't fetch ExternalID, URL: ", newJob.URL)
		} else {
    	    jobs = append(jobs, newJob)
		}
    }
	return jobs, nil
}
