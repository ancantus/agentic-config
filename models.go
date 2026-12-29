package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strings"
)

type ModelsFile struct {
	Providers map[string]ModelProvider `toml:"providers"`
}

type ModelProvider struct {
	BaseURL string               `toml:"base_url"`
	APIKey  string               `toml:"api_key"`
	Models  map[string]ModelSpec `toml:"models"`
}

type ModelSpec struct {
	Name            *string  `toml:"name"`
	ContextWindow   *int     `toml:"context_window"`
	MaxTokens       *int     `toml:"max_tokens"`
	Tools           *bool    `toml:"tools"`
	Reasoning       *bool    `toml:"reasoning"`
	ReasoningEffort []string `toml:"reasoning_effort"`
	Input           []string `toml:"input"`
}

func (pr Provider) hasModelsConfig() bool {
	return pr.ModelsConfig != "" && pr.ModelsFormat != ""
}

func (pr Provider) modelsConfigDest(home string) string {
	raw := pr.ModelsConfig
	if pr.ModelsConfigWindows != "" && runtime.GOOS == "windows" {
		raw = pr.ModelsConfigWindows
	}
	return expandHome(raw, home)
}

func deployModelsConfig(p *Payload, pr Provider, home string) (bool, error) {
	if !pr.hasModelsConfig() || p.Models == nil || len(p.Models.Providers) == 0 {
		return false, nil
	}
	dest := pr.modelsConfigDest(home)
	data, err := os.ReadFile(dest)
	if err != nil {
		if os.IsNotExist(err) {
			return false, fmt.Errorf("models config %s does not exist (create the runner config first)", dest)
		}
		return false, err
	}
	patched, changed, err := patchModelsConfig(data, pr.ModelsFormat, p.Models)
	if err != nil {
		return false, fmt.Errorf("patching %s: %w", dest, err)
	}
	if !changed {
		return false, nil
	}
	if err := writeAtomic(dest, patched); err != nil {
		return false, err
	}
	return true, nil
}

func writeAtomic(dest string, data []byte) error {
	dir := filepath.Dir(dest)
	mode := os.FileMode(0o644)
	if info, err := os.Stat(dest); err == nil {
		mode = info.Mode().Perm()
	}
	tmp, err := os.CreateTemp(dir, ".agentic-config-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Chmod(tmpName, mode); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return os.Rename(tmpName, dest)
}

func checkModelsConfig(p *Payload, name string, pr Provider, home string) (statusRow, bool) {
	if !pr.hasModelsConfig() || p.Models == nil || len(p.Models.Providers) == 0 {
		return statusRow{}, false
	}
	row := statusRow{provider: name, artifact: "models"}
	dest := pr.modelsConfigDest(home)
	data, err := os.ReadFile(dest)
	if err != nil {
		if os.IsNotExist(err) {
			row.status = "missing"
			row.detail = dest + " does not exist"
			return row, true
		}
		row.status = "drifted"
		row.detail = err.Error()
		return row, true
	}
	diffs, err := diffModelsConfig(data, pr.ModelsFormat, p.Models)
	if err != nil {
		row.status = "drifted"
		row.detail = err.Error()
		return row, true
	}
	if len(diffs) > 0 {
		row.status = "drifted"
		row.detail = strings.Join(diffs, "; ")
		return row, true
	}
	row.status = "in-sync"
	row.detail = "managed model fields match models.toml"
	return row, true
}

func patchModelsConfig(data []byte, format string, models *ModelsFile) ([]byte, bool, error) {
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, false, err
	}
	if doc == nil {
		doc = map[string]any{}
	}
	changed := false
	switch format {
	case "pi":
		var err error
		changed, err = applyModelsPi(doc, models)
		if err != nil {
			return nil, false, err
		}
	case "opencode":
		var err error
		changed, err = applyModelsOpenCode(doc, models)
		if err != nil {
			return nil, false, err
		}
	default:
		return nil, false, fmt.Errorf("unsupported models_format %q", format)
	}
	if !changed {
		return data, false, nil
	}
	out, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, false, err
	}
	out = append(out, '\n')
	return out, true, nil
}

func diffModelsConfig(data []byte, format string, models *ModelsFile) ([]string, error) {
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	if doc == nil {
		doc = map[string]any{}
	}
	switch format {
	case "pi":
		return diffModelsPi(doc, models), nil
	case "opencode":
		return diffModelsOpenCode(doc, models), nil
	default:
		return nil, fmt.Errorf("unsupported models_format %q", format)
	}
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func ensureMap(parent map[string]any, key string) map[string]any {
	if existing, ok := parent[key].(map[string]any); ok {
		return existing
	}
	m := map[string]any{}
	parent[key] = m
	return m
}

func getMap(parent map[string]any, key string) (map[string]any, bool) {
	m, ok := parent[key].(map[string]any)
	return m, ok
}

func setIfDiff(m map[string]any, key string, want any) bool {
	if got, ok := m[key]; ok && jsonEqual(got, want) {
		return false
	}
	m[key] = want
	return true
}

func jsonEqual(a, b any) bool {
	ab, err1 := json.Marshal(a)
	bb, err2 := json.Marshal(b)
	if err1 != nil || err2 != nil {
		return reflect.DeepEqual(a, b)
	}
	return string(ab) == string(bb)
}

func checkField(diffs *[]string, path string, m map[string]any, key string, want any) {
	got, ok := m[key]
	if !ok {
		*diffs = append(*diffs, fmt.Sprintf("%s missing", path))
		return
	}
	if !jsonEqual(got, want) {
		*diffs = append(*diffs, fmt.Sprintf("%s is %v, want %v", path, got, want))
	}
}

// --- pi format ---

func applyModelsPi(doc map[string]any, models *ModelsFile) (bool, error) {
	changed := false
	providers := ensureMap(doc, "providers")
	for _, provName := range sortedKeys(models.Providers) {
		mp := models.Providers[provName]
		prov := ensureMap(providers, provName)
		if mp.BaseURL != "" && setIfDiff(prov, "baseUrl", mp.BaseURL) {
			changed = true
		}
		if mp.APIKey != "" && setIfDiff(prov, "apiKey", mp.APIKey) {
			changed = true
		}
		var list []any
		if raw, ok := prov["models"].([]any); ok {
			list = raw
		}
		byID := map[string]map[string]any{}
		for _, item := range list {
			if m, ok := item.(map[string]any); ok {
				if id, ok := m["id"].(string); ok {
					byID[id] = m
				}
			}
		}
		for _, modelID := range sortedKeys(mp.Models) {
			spec := mp.Models[modelID]
			entry, ok := byID[modelID]
			if !ok {
				entry = map[string]any{"id": modelID}
				list = append(list, entry)
				byID[modelID] = entry
				changed = true
			}
			if spec.Name != nil && setIfDiff(entry, "name", *spec.Name) {
				changed = true
			}
			if spec.ContextWindow != nil && setIfDiff(entry, "contextWindow", *spec.ContextWindow) {
				changed = true
			}
			if spec.MaxTokens != nil && setIfDiff(entry, "maxTokens", *spec.MaxTokens) {
				changed = true
			}
			if len(spec.Input) > 0 && setIfDiff(entry, "input", spec.Input) {
				changed = true
			}
			if spec.Reasoning != nil && setIfDiff(entry, "reasoning", *spec.Reasoning) {
				changed = true
			}
			if spec.Tools != nil {
				compat := ensureMap(entry, "compat")
				if setIfDiff(compat, "supportsTools", *spec.Tools) {
					changed = true
				}
			}
		}
		prov["models"] = list
	}
	return changed, nil
}

func diffModelsPi(doc map[string]any, models *ModelsFile) []string {
	var diffs []string
	providers, ok := getMap(doc, "providers")
	if !ok {
		return []string{"providers missing"}
	}
	for _, provName := range sortedKeys(models.Providers) {
		mp := models.Providers[provName]
		prov, ok := getMap(providers, provName)
		if !ok {
			diffs = append(diffs, fmt.Sprintf("providers.%s missing", provName))
			continue
		}
		if mp.BaseURL != "" {
			checkField(&diffs, "providers."+provName+".baseUrl", prov, "baseUrl", mp.BaseURL)
		}
		if mp.APIKey != "" {
			checkField(&diffs, "providers."+provName+".apiKey", prov, "apiKey", mp.APIKey)
		}
		list, _ := prov["models"].([]any)
		byID := map[string]map[string]any{}
		for _, item := range list {
			if m, ok := item.(map[string]any); ok {
				if id, ok := m["id"].(string); ok {
					byID[id] = m
				}
			}
		}
		for _, modelID := range sortedKeys(mp.Models) {
			spec := mp.Models[modelID]
			prefix := fmt.Sprintf("providers.%s.models[%s]", provName, modelID)
			entry, ok := byID[modelID]
			if !ok {
				diffs = append(diffs, prefix+" missing")
				continue
			}
			if spec.Name != nil {
				checkField(&diffs, prefix+".name", entry, "name", *spec.Name)
			}
			if spec.ContextWindow != nil {
				checkField(&diffs, prefix+".contextWindow", entry, "contextWindow", *spec.ContextWindow)
			}
			if spec.MaxTokens != nil {
				checkField(&diffs, prefix+".maxTokens", entry, "maxTokens", *spec.MaxTokens)
			}
			if len(spec.Input) > 0 {
				checkField(&diffs, prefix+".input", entry, "input", spec.Input)
			}
			if spec.Reasoning != nil {
				checkField(&diffs, prefix+".reasoning", entry, "reasoning", *spec.Reasoning)
			}
			if spec.Tools != nil {
				compat, ok := getMap(entry, "compat")
				if !ok {
					diffs = append(diffs, prefix+".compat.supportsTools missing")
				} else {
					checkField(&diffs, prefix+".compat.supportsTools", compat, "supportsTools", *spec.Tools)
				}
			}
		}
	}
	return diffs
}

// --- opencode format ---

func applyModelsOpenCode(doc map[string]any, models *ModelsFile) (bool, error) {
	changed := false
	providers := ensureMap(doc, "providers")
	for _, provName := range sortedKeys(models.Providers) {
		mp := models.Providers[provName]
		prov := ensureMap(providers, provName)
		if mp.BaseURL != "" || mp.APIKey != "" {
			settings := ensureMap(prov, "settings")
			if mp.BaseURL != "" && setIfDiff(settings, "baseURL", mp.BaseURL) {
				changed = true
			}
			if mp.APIKey != "" && setIfDiff(settings, "apiKey", mp.APIKey) {
				changed = true
			}
		}
		modelsMap := ensureMap(prov, "models")
		for _, modelID := range sortedKeys(mp.Models) {
			spec := mp.Models[modelID]
			entry, ok := getMap(modelsMap, modelID)
			if !ok {
				entry = map[string]any{"modelID": modelID}
				modelsMap[modelID] = entry
				changed = true
			}
			if spec.Name != nil && setIfDiff(entry, "name", *spec.Name) {
				changed = true
			}
			if spec.ContextWindow != nil || spec.MaxTokens != nil {
				limit := ensureMap(entry, "limit")
				if spec.ContextWindow != nil && setIfDiff(limit, "context", *spec.ContextWindow) {
					changed = true
				}
				if spec.MaxTokens != nil && setIfDiff(limit, "output", *spec.MaxTokens) {
					changed = true
				}
			}
			if spec.Tools != nil || spec.Reasoning != nil || len(spec.ReasoningEffort) > 0 {
				caps := ensureMap(entry, "capabilities")
				if spec.Tools != nil && setIfDiff(caps, "tools", *spec.Tools) {
					changed = true
				}
				if spec.Reasoning != nil || len(spec.ReasoningEffort) > 0 {
					reasoning := ensureMap(caps, "reasoning")
					if spec.Reasoning != nil && setIfDiff(reasoning, "supported", *spec.Reasoning) {
						changed = true
					}
					if len(spec.ReasoningEffort) > 0 && setIfDiff(reasoning, "effort", spec.ReasoningEffort) {
						changed = true
					}
				}
			}
		}
	}
	return changed, nil
}

func diffModelsOpenCode(doc map[string]any, models *ModelsFile) []string {
	var diffs []string
	providers, ok := getMap(doc, "providers")
	if !ok {
		return []string{"providers missing"}
	}
	for _, provName := range sortedKeys(models.Providers) {
		mp := models.Providers[provName]
		prov, ok := getMap(providers, provName)
		if !ok {
			diffs = append(diffs, fmt.Sprintf("providers.%s missing", provName))
			continue
		}
		if mp.BaseURL != "" || mp.APIKey != "" {
			settings, ok := getMap(prov, "settings")
			if !ok {
				diffs = append(diffs, fmt.Sprintf("providers.%s.settings missing", provName))
			} else {
				if mp.BaseURL != "" {
					checkField(&diffs, "providers."+provName+".settings.baseURL", settings, "baseURL", mp.BaseURL)
				}
				if mp.APIKey != "" {
					checkField(&diffs, "providers."+provName+".settings.apiKey", settings, "apiKey", mp.APIKey)
				}
			}
		}
		modelsMap, ok := getMap(prov, "models")
		if !ok {
			diffs = append(diffs, fmt.Sprintf("providers.%s.models missing", provName))
			continue
		}
		for _, modelID := range sortedKeys(mp.Models) {
			spec := mp.Models[modelID]
			prefix := fmt.Sprintf("providers.%s.models.%s", provName, modelID)
			entry, ok := getMap(modelsMap, modelID)
			if !ok {
				diffs = append(diffs, prefix+" missing")
				continue
			}
			if spec.Name != nil {
				checkField(&diffs, prefix+".name", entry, "name", *spec.Name)
			}
			if spec.ContextWindow != nil || spec.MaxTokens != nil {
				limit, ok := getMap(entry, "limit")
				if !ok {
					diffs = append(diffs, prefix+".limit missing")
				} else {
					if spec.ContextWindow != nil {
						checkField(&diffs, prefix+".limit.context", limit, "context", *spec.ContextWindow)
					}
					if spec.MaxTokens != nil {
						checkField(&diffs, prefix+".limit.output", limit, "output", *spec.MaxTokens)
					}
				}
			}
			if spec.Tools != nil || spec.Reasoning != nil || len(spec.ReasoningEffort) > 0 {
				caps, ok := getMap(entry, "capabilities")
				if !ok {
					diffs = append(diffs, prefix+".capabilities missing")
				} else {
					if spec.Tools != nil {
						checkField(&diffs, prefix+".capabilities.tools", caps, "tools", *spec.Tools)
					}
					if spec.Reasoning != nil || len(spec.ReasoningEffort) > 0 {
						reasoning, ok := getMap(caps, "reasoning")
						if !ok {
							diffs = append(diffs, prefix+".capabilities.reasoning missing")
						} else {
							if spec.Reasoning != nil {
								checkField(&diffs, prefix+".capabilities.reasoning.supported", reasoning, "supported", *spec.Reasoning)
							}
							if len(spec.ReasoningEffort) > 0 {
								checkField(&diffs, prefix+".capabilities.reasoning.effort", reasoning, "effort", spec.ReasoningEffort)
							}
						}
					}
				}
			}
		}
	}
	return diffs
}
