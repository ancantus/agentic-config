package main

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

//go:embed AGENTS.md providers.toml skills overlays
var embeddedFS embed.FS

type FileContent struct {
	Data []byte
	Mode os.FileMode
}

type Provider struct {
	Enabled             bool   `toml:"enabled"`
	Instructions        string `toml:"instructions"`
	InstructionsWindows string `toml:"instructions_windows"`
	SkillsDir           string `toml:"skills_dir"`
	SkillsDirWindows    string `toml:"skills_dir_windows"`
}

type providersFile struct {
	Providers map[string]Provider `toml:"providers"`
}

// Payload is the configuration to deploy: one instructions file, one
// provider registry, zero or more skills (name -> relpath -> content), and
// zero or more per-provider instruction overlays (provider -> content).
type Payload struct {
	Instructions FileContent
	Providers    map[string]Provider
	Skills       map[string]map[string]FileContent
	Overlays     map[string]FileContent
	SourceDir    string // checkout dir in --source mode; "" means embedded
}

func (p *Payload) embedded() bool { return p.SourceDir == "" }

func loadPayload(source string) (*Payload, error) {
	var files map[string]FileContent
	var err error
	sourceDir := ""
	if source != "" {
		sourceDir, err = filepath.Abs(source)
		if err != nil {
			return nil, err
		}
		files, err = loadSourceFiles(sourceDir)
	} else {
		files, err = loadEmbeddedFiles()
	}
	if err != nil {
		return nil, err
	}

	instr, ok := files["AGENTS.md"]
	if !ok {
		return nil, fmt.Errorf("payload is missing AGENTS.md")
	}
	provRaw, ok := files["providers.toml"]
	if !ok {
		return nil, fmt.Errorf("payload is missing providers.toml")
	}
	var pf providersFile
	if err := toml.Unmarshal(provRaw.Data, &pf); err != nil {
		return nil, fmt.Errorf("parsing providers.toml: %w", err)
	}
	if len(pf.Providers) == 0 {
		return nil, fmt.Errorf("providers.toml defines no providers")
	}

	skills := map[string]map[string]FileContent{}
	for key := range files {
		parts := strings.Split(key, "/")
		if len(parts) == 3 && parts[0] == "skills" && parts[2] == "SKILL.md" {
			skills[parts[1]] = map[string]FileContent{}
		}
	}
	for key, content := range files {
		parts := strings.Split(key, "/")
		if len(parts) >= 3 && parts[0] == "skills" {
			if _, ok := skills[parts[1]]; ok {
				skills[parts[1]][strings.Join(parts[2:], "/")] = content
			}
		}
	}

	overlays := map[string]FileContent{}
	for key, content := range files {
		parts := strings.Split(key, "/")
		if len(parts) != 2 || parts[0] != "overlays" {
			continue
		}
		if !strings.HasSuffix(parts[1], ".md") || parts[1] == "README.md" {
			continue
		}
		overlays[strings.TrimSuffix(parts[1], ".md")] = content
	}
	for _, name := range overlayNames(overlays) {
		if _, ok := pf.Providers[name]; !ok {
			return nil, fmt.Errorf("overlays/%s.md: unknown provider %q (known: %s)", name, name, strings.Join(providerNames(pf.Providers), ", "))
		}
	}

	return &Payload{
		Instructions: instr,
		Providers:    pf.Providers,
		Skills:       skills,
		Overlays:     overlays,
		SourceDir:    sourceDir,
	}, nil
}

func loadEmbeddedFiles() (map[string]FileContent, error) {
	files := map[string]FileContent{}
	err := fs.WalkDir(embeddedFS, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if path != "AGENTS.md" && path != "providers.toml" && !strings.HasPrefix(path, "skills/") && !strings.HasPrefix(path, "overlays/") {
			return nil
		}
		data, err := embeddedFS.ReadFile(path)
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		files[path] = FileContent{Data: data, Mode: info.Mode().Perm()}
		return nil
	})
	return files, err
}

func loadSourceFiles(root string) (map[string]FileContent, error) {
	if st, err := os.Stat(root); err != nil || !st.IsDir() {
		if err == nil {
			err = fmt.Errorf("%s is not a directory", root)
		}
		return nil, fmt.Errorf("source dir: %w", err)
	}
	files := map[string]FileContent{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		relSlash := filepath.ToSlash(rel)
		if d.IsDir() {
			if relSlash == ".git" || relSlash == "bin" {
				return filepath.SkipDir
			}
			if relSlash != "." && !strings.HasPrefix(relSlash, "skills") && !strings.HasPrefix(relSlash, "overlays") {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		if relSlash != "AGENTS.md" && relSlash != "providers.toml" && !strings.HasPrefix(relSlash, "skills/") && !strings.HasPrefix(relSlash, "overlays/") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		files[relSlash] = FileContent{Data: data, Mode: info.Mode().Perm()}
		return nil
	})
	return files, err
}

func (pr Provider) instructionsDest(home string) string {
	raw := pr.Instructions
	if runtime.GOOS == "windows" && pr.InstructionsWindows != "" {
		raw = pr.InstructionsWindows
	}
	return expandHome(raw, home)
}

func (pr Provider) skillsDest(home string) string {
	raw := pr.SkillsDir
	if runtime.GOOS == "windows" && pr.SkillsDirWindows != "" {
		raw = pr.SkillsDirWindows
	}
	return expandHome(raw, home)
}

func expandHome(raw, home string) string {
	s := strings.ReplaceAll(raw, "\\", "/")
	if s == "~" {
		return home
	}
	if strings.HasPrefix(s, "~/") {
		return filepath.Join(home, filepath.FromSlash(s[2:]))
	}
	return filepath.FromSlash(s)
}

func providerNames(providers map[string]Provider) []string {
	names := make([]string, 0, len(providers))
	for name := range providers {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func selectProviders(p *Payload, only []string) ([]string, error) {
	if len(only) == 0 {
		var names []string
		for _, name := range providerNames(p.Providers) {
			if p.Providers[name].Enabled {
				names = append(names, name)
			}
		}
		return names, nil
	}
	seen := map[string]bool{}
	var names []string
	for _, name := range only {
		pr, ok := p.Providers[name]
		if !ok {
			return nil, fmt.Errorf("unknown provider %q (known: %s)", name, strings.Join(providerNames(p.Providers), ", "))
		}
		if !pr.Enabled {
			return nil, fmt.Errorf("provider %q is not enabled in providers.toml", name)
		}
		if !seen[name] {
			seen[name] = true
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names, nil
}

func toolDir(home string) string { return filepath.Join(home, ".config", "agentic-config") }
func payloadDir(home string) string {
	return filepath.Join(toolDir(home), "payload")
}
func storeInstructionsPath(home string) string {
	return filepath.Join(payloadDir(home), "AGENTS.md")
}
func storeOverlayInstructionsPath(home, provider string) string {
	return filepath.Join(payloadDir(home), "overlays", provider+".md")
}
func storeSkillsRoot(home string) string {
	return filepath.Join(payloadDir(home), "skills")
}
func manifestPath(home string) string {
	return filepath.Join(toolDir(home), "manifest.json")
}

func overlayNames(overlays map[string]FileContent) []string {
	names := make([]string, 0, len(overlays))
	for name := range overlays {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// hasOverlay reports whether a provider has a non-empty overlay file.
func (p *Payload) hasOverlay(provider string) bool {
	content, ok := p.Overlays[provider]
	return ok && strings.TrimSpace(string(content.Data)) != ""
}

func (p *Payload) hasAnyOverlay() bool {
	for name := range p.Overlays {
		if p.hasOverlay(name) {
			return true
		}
	}
	return false
}

// instructionsFor returns the instructions deployed to one provider: the
// base file verbatim, or the base file with the provider overlay appended
// under a heading.
func (p *Payload) instructionsFor(provider string) FileContent {
	if !p.hasOverlay(provider) {
		return p.Instructions
	}
	composed := composeInstructions(p.Instructions.Data, p.Overlays[provider].Data, provider)
	return FileContent{Data: composed, Mode: p.Instructions.Mode}
}

func composeInstructions(base, overlay []byte, provider string) []byte {
	var b strings.Builder
	b.WriteString(strings.TrimRight(string(base), " \t\r\n"))
	b.WriteString("\n\n## Provider-specific instructions for " + provider + "\n\n")
	b.WriteString(strings.TrimSpace(string(overlay)))
	b.WriteByte('\n')
	return []byte(b.String())
}

func (p *Payload) skillsSourceRoot(home string) string {
	if !p.embedded() {
		return filepath.Join(p.SourceDir, "skills")
	}
	return storeSkillsRoot(home)
}

// instructionsSourcePath returns where deploy links an instructions file
// from on symlink platforms: the composed-file store for overlay providers,
// the checkout in --source mode, or the payload store in embedded mode.
func (p *Payload) instructionsSourcePath(provider, home string) string {
	if p.hasOverlay(provider) {
		return storeOverlayInstructionsPath(home, provider)
	}
	if !p.embedded() {
		return filepath.Join(p.SourceDir, "AGENTS.md")
	}
	return storeInstructionsPath(home)
}

func skillNames(p *Payload) []string {
	names := make([]string, 0, len(p.Skills))
	for name := range p.Skills {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
