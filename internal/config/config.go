package config

type Config struct {
	Title string
	Logo  *string
}

func NewConfig(input *Config) (*Config, error) {
	return &Config{
		Title: input.Title,
		Logo:  nil,
	}, nil
}
