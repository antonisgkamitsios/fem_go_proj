package app

const (
	Development = "development"
	Production  = "production"
	Staging     = "staging"
	Testing     = "testing"
)

var ValidEnvironments = []string{
	Development,
	Production,
	Staging,
	Testing,
}
