package enums

// Environment identifies the target SafeHaven API environment.
type Environment string

const (
	// EnvironmentSandbox targets SafeHaven's sandbox API (https://api.sandbox.safehavenmfb.com).
	EnvironmentSandbox Environment = "sandbox"
	// EnvironmentProduction targets SafeHaven's live API (https://api.safehavenmfb.com).
	EnvironmentProduction Environment = "production"
)
