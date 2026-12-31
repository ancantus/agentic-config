package main

import (
	"path/filepath"
	"testing"
)

func TestCopilotProvider(t *testing.T) {
	p, err := loadPayload("")
	if err != nil {
		t.Fatalf("loadPayload failed: %v", err)
	}

	provider, ok := p.Providers["copilot"]
	if !ok || !provider.Enabled {
		t.Fatal("expected Copilot to be an enabled provider")
	}
	home := filepath.Join("home", "user")
	if got, want := provider.instructionsDest(home), filepath.Join(home, ".copilot", "copilot-instructions.md"); got != want {
		t.Errorf("instructions destination = %q, want %q", got, want)
	}
	if got, want := provider.skillsDest(home), filepath.Join(home, ".copilot", "skills"); got != want {
		t.Errorf("skills destination = %q, want %q", got, want)
	}

	names, err := selectProviders(p, nil)
	if err != nil {
		t.Fatalf("selectProviders failed: %v", err)
	}
	for _, name := range names {
		if name == "copilot" {
			return
		}
	}
	t.Fatal("default provider selection did not include Copilot")
}
