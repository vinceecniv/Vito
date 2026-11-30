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

func TestEffort(t *testing.T) {
	groq := "https://api.groq.com/openai/v1"
	for _, c := range []struct {
		cfg  config.Cleanup
		want string
	}{
		{config.Cleanup{OpenAIBaseURL: groq, OpenAIModel: "openai/gpt-oss-120b"}, "low"},
		{config.Cleanup{OpenAIBaseURL: groq, OpenAIModel: "openai/gpt-oss-20b", ReasoningEffort: "medium"}, "medium"},
		{config.Cleanup{OpenAIBaseURL: groq, OpenAIModel: "qwen/qwen3.6-27b"}, ""},
		{config.Cleanup{OpenAIBaseURL: "http://127.0.0.1:11434/v1", OpenAIModel: "gpt-oss:20b"}, ""},
	} {
		if got := Effort(c.cfg); got != c.want {
			t.Errorf("Effort(%s, %q) = %q, want %q", c.cfg.OpenAIModel, c.cfg.ReasoningEffort, got, c.want)
		}
	}
}

func TestEffortForCommand(t *testing.T) {
	c := NewOpenAICleaner(config.Cleanup{OpenAIBaseURL: "https://api.groq.com/openai/v1", OpenAIModel: "openai/gpt-oss-20b"})
	if got := c.effortFor(""); got != "low" {
		t.Errorf("plain cleanup: %q, want low", got)
	}
	if got := c.effortFor("vat samen"); got != "" {
		t.Errorf("command: %q, want the provider's default", got)
	}
}
