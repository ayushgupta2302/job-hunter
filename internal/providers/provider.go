package providers

type Provider interface {
	FetchJobs() ([]Job, error)
	GetCompanyName() string
}
