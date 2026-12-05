package config

// ProviderConfig describes a provider endpoint and its routing preference.
// Credentials are referenced by environment-variable name, never stored.
type ProviderConfig struct {
	Name             string `yaml:"name"`
	Type             string `yaml:"type"`
	BaseURL          string `yaml:"base_url"`
	APIKeyEnv        string `yaml:"api_key_env,omitempty"`
	PreferTier       string `yaml:"prefer_tier,omitempty"`
	Locality         string `yaml:"locality,omitempty"`
	LocalityEndpoint string `yaml:"locality_endpoint,omitempty"`
}
