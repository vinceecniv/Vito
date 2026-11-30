package cleanup

import (
	"testing"

	"vito/internal/config"
)

func TestWarmURL(t *testing.T) {
	for _, c := range []struct {
		cfg  config.Cleanup
		want string
	}{
		{config.Cleanup{Provider: "anthropic"}, "https://api.anthropic.com/"},
		{config.Cleanup{Provider: "openai", OpenAIBaseURL: "https://api.groq.com/openai/v1"}, "https://api.groq.com/"},
		{config.Cleanup{Provider: "openai", OpenAIBaseURL: "http://127.0.0.1:11434/v1"}, ""},
		{config.Cleanup{Provider: "openai", OpenAIBaseURL: "https://localhost:8080/v1"}, ""},
		{config.Cleanup{Provider: "openai", OpenAIBaseURL: ""}, ""},
	} {
		if got := warmURL(c.cfg); got != c.want {
			t.Errorf("warmURL(%+v) = %q, want %q", c.cfg, got, c.want)
		}
	}
}
