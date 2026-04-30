package providers

import "strings"

var targetKeywords = []string{
	"backend",
	"software engineer",
	"c++",
	"golang",
	"go",
	"distributed systems",
	"networking",
	"infrastructure",
	"platform",
	"systems",
	"low latency",
}

func IsRelevantJob(title string) bool {
	title = strings.ToLower(title)

	for _, keyword := range targetKeywords {
		if strings.Contains(title, keyword) {
			return true
		}
	}

	return false
}
