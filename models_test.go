package main

import (
	"encoding/json"
	"testing"
)

func intPtr(v int) *int    { return &v }
func boolPtr(v bool) *bool { return &v }

func TestPatchModelsPi(t *testing.T) {
	input := `{
  "$schema": "https://pi.dev/schemas/models.schema.json",
  "providers": {
    "llama": {
      "baseUrl": "http://192.168.1.2:11434/v1",
      "api": "openai-completions",
      "apiKey": "dummy",
      "models": [
        {
          "id": "qwen35",
          "name": "Qwen3.5",
          "contextWindow": 32768,
          "maxTokens": 4096,
          "input": ["text", "image"],
          "reasoning": false,
          "compat": {
            "supportsTools": false,
            "supportsDeveloperRole": false,
            "thinkingFormat": "qwen"
          }
        }
      ]
    }
  }
}`
	models := &ModelsFile{
		Providers: map[string]ModelProvider{
			"llama": {
				Models: map[string]ModelSpec{
					"qwen35": {
						ContextWindow: intPtr(65536),
						MaxTokens:     intPtr(8192),
						Tools:         boolPtr(true),
						Reasoning:     boolPtr(true),
					},
				},
			},
		},
	}

	out, changed, err := patchModelsConfig([]byte(input), "pi", models)
	if err != nil {
		t.Fatalf("patchModelsConfig failed: %v", err)
	}
	if !changed {
		t.Fatalf("expected changed=true")
	}

	diffs, err := diffModelsConfig(out, "pi", models)
	if err != nil {
		t.Fatalf("diffModelsConfig failed: %v", err)
	}
	if len(diffs) > 0 {
		t.Fatalf("expected no diffs after patch, got %v", diffs)
	}

	// Verify idempotency.
	_, changed2, err := patchModelsConfig(out, "pi", models)
	if err != nil {
		t.Fatalf("second patchModelsConfig failed: %v", err)
	}
	if changed2 {
		t.Fatalf("expected second patch to be a no-op")
	}

	// Verify unmanaged fields are preserved.
	var doc map[string]any
	if err := json.Unmarshal(out, &doc); err != nil {
		t.Fatalf("unmarshal output: %v", err)
	}
	if doc["$schema"] != "https://pi.dev/schemas/models.schema.json" {
		t.Fatalf("$schema was not preserved")
	}
	llama := doc["providers"].(map[string]any)["llama"].(map[string]any)
	if llama["api"] != "openai-completions" {
		t.Fatalf("provider api was not preserved")
	}
	model := llama["models"].([]any)[0].(map[string]any)
	if model["name"] != "Qwen3.5" {
		t.Fatalf("unmanaged model name was overwritten: %v", model["name"])
	}
	compat := model["compat"].(map[string]any)
	if compat["thinkingFormat"] != "qwen" {
		t.Fatalf("unmanaged compat.thinkingFormat was not preserved")
	}
	if compat["supportsTools"] != true {
		t.Fatalf("expected compat.supportsTools=true, got %v", compat["supportsTools"])
	}
}

func TestPatchModelsOpenCode(t *testing.T) {
	input := `{
  "$schema": "https://opencode.ai/config.json",
  "compaction": {
    "auto": true
  },
  "providers": {
    "opencode": {
      "settings": {
        "baseURL": "https://opencode.ai/zen/v1"
      }
    },
    "llama": {
      "name": "llama.cpp",
      "package": "@opencode/ai/providers/openai-compatible",
      "settings": {
        "baseURL": "http://192.168.1.2:11434/v1",
        "apiKey": "dummy"
      },
      "models": {
        "qwen35": {
          "modelID": "qwen35",
          "name": "Qwen3.5 35B",
          "limit": {
            "context": 32768,
            "output": 4096
          },
          "capabilities": {
            "tools": true,
            "reasoning": {
              "supported": true,
              "effort": ["low", "medium", "high"]
            }
          },
          "compatibility": {
            "reasoningField": "reasoning"
          }
        }
      }
    }
  }
}`
	models := &ModelsFile{
		Providers: map[string]ModelProvider{
			"llama": {
				Models: map[string]ModelSpec{
					"qwen35": {
						ContextWindow: intPtr(65536),
						MaxTokens:     intPtr(8192),
						Tools:         boolPtr(true),
						Reasoning:     boolPtr(true),
					},
				},
			},
		},
	}

	out, changed, err := patchModelsConfig([]byte(input), "opencode", models)
	if err != nil {
		t.Fatalf("patchModelsConfig failed: %v", err)
	}
	if !changed {
		t.Fatalf("expected changed=true")
	}

	diffs, err := diffModelsConfig(out, "opencode", models)
	if err != nil {
		t.Fatalf("diffModelsConfig failed: %v", err)
	}
	if len(diffs) > 0 {
		t.Fatalf("expected no diffs after patch, got %v", diffs)
	}

	// Verify unmanaged fields are preserved.
	var doc map[string]any
	if err := json.Unmarshal(out, &doc); err != nil {
		t.Fatalf("unmarshal output: %v", err)
	}
	if _, ok := doc["compaction"]; !ok {
		t.Fatalf("compaction was not preserved")
	}
	providers := doc["providers"].(map[string]any)
	if _, ok := providers["opencode"]; !ok {
		t.Fatalf("unmanaged provider 'opencode' was not preserved")
	}
	qwen := providers["llama"].(map[string]any)["models"].(map[string]any)["qwen35"].(map[string]any)
	if qwen["name"] != "Qwen3.5 35B" {
		t.Fatalf("unmanaged model name was overwritten: %v", qwen["name"])
	}
	reasoning := qwen["capabilities"].(map[string]any)["reasoning"].(map[string]any)
	if len(reasoning["effort"].([]any)) != 3 {
		t.Fatalf("unmanaged reasoning.effort was not preserved")
	}
	compat := qwen["compatibility"].(map[string]any)
	if compat["reasoningField"] != "reasoning" {
		t.Fatalf("unmanaged compatibility.reasoningField was not preserved")
	}
}
