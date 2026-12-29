package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Manifest struct {
	Version   int                        `json:"version"`
	Providers map[string]ManagedProvider `json:"providers"`
}

type ManagedProvider struct {
	Skills []string `json:"skills"`
}

func loadManifest(home string) (*Manifest, error) {
	m := &Manifest{Version: 1, Providers: map[string]ManagedProvider{}}
	data, err := os.ReadFile(manifestPath(home))
	if err != nil {
		if os.IsNotExist(err) {
			return m, nil
		}
		return nil, err
	}
	if err := json.Unmarshal(data, m); err != nil {
		return nil, fmt.Errorf("parsing manifest: %w", err)
	}
	if m.Providers == nil {
		m.Providers = map[string]ManagedProvider{}
	}
	return m, nil
}

func saveManifest(home string, m *Manifest) error {
	dir := toolDir(home)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmp, err := os.CreateTemp(dir, "manifest-*.json.tmp")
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
	return os.Rename(tmpName, manifestPath(home))
}

func runDeploy(p *Payload, names []string, home string, isUpdate bool) int {
	if isUpdate && p.embedded() {
		fmt.Println("update: redeploying the payload embedded in this binary (rebuild the binary to pick up config changes)")
	}
	if reflinkSupported() && p.embedded() {
		if err := materializePayload(p, home); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
	} else if reflinkSupported() && p.hasAnyOverlay() {
		if err := materializeOverlayStore(p, home); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
	}
	manifest, err := loadManifest(home)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	failures := 0
	for _, name := range names {
		if err := deployProvider(p, name, home, manifest); err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", name, err)
			failures++
			continue
		}
		note := ""
		if p.hasOverlay(name) || p.hasOverlaySkills(name) {
			note = " (with overlay)"
		}
		msg := fmt.Sprintf("deployed instructions%s + %d skill(s)", note, len(p.skillsFor(name)))
		if updated, err := deployModelsConfig(p, p.Providers[name], home); err != nil {
			fmt.Fprintf(os.Stderr, "%s: models: %v\n", name, err)
			failures++
			continue
		} else if updated {
			msg += " + models"
		}
		fmt.Printf("%s: %s\n", name, msg)
	}
	if failures > 0 {
		return 1
	}
	return 0
}

func deployProvider(p *Payload, name, home string, manifest *Manifest) error {
	pr := p.Providers[name]
	instrSrc := p.instructionsSourcePath(name, home)

	dest := pr.instructionsDest(home)
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	if err := writeCopyFile(dest, p.instructionsFor(name), instrSrc); err != nil {
		return err
	}

	skillsDir := pr.skillsDest(home)
	if err := os.MkdirAll(skillsDir, 0o755); err != nil {
		return err
	}
	effective := p.skillsFor(name)
	current := p.skillNamesFor(name)
	for _, skill := range current {
		skillDest := filepath.Join(skillsDir, skill)
		srcRoot := p.skillSourcePath(name, skill, home)
		if err := copySkill(effective[skill], skillDest, srcRoot); err != nil {
			return err
		}
	}

	// Mirror managed only: delete skills we previously deployed that are no
	// longer in the payload; never touch skills we did not deploy.
	currentSet := map[string]bool{}
	for _, s := range current {
		currentSet[s] = true
	}
	for _, old := range manifest.Providers[name].Skills {
		if currentSet[old] || old != filepath.Base(old) {
			continue
		}
		if err := os.RemoveAll(filepath.Join(skillsDir, old)); err != nil {
			return err
		}
	}
	manifest.Providers[name] = ManagedProvider{Skills: current}
	return saveManifest(home, manifest)
}

// cleanRelPath validates a payload-relative skill file path and returns
// its OS form. Skill file relpaths come from the payload walk; refuse
// escapes.
func cleanRelPath(rel string) (string, error) {
	clean := filepath.Clean(filepath.FromSlash(rel))
	if clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("skill file %q escapes its directory", rel)
	}
	return clean, nil
}

// copySkill makes destDir match files exactly. The previous contents are
// removed first, so stale files cannot linger past a deploy and the
// result hashes to the current payload. RemoveAll on a stale symlink
// removes the link itself, not its target.
func copySkill(files map[string]FileContent, destDir, srcRoot string) error {
	if err := os.RemoveAll(destDir); err != nil {
		return err
	}
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return err
	}
	rels := make([]string, 0, len(files))
	for rel := range files {
		rels = append(rels, rel)
	}
	sort.Strings(rels)
	for _, rel := range rels {
		clean, err := cleanRelPath(rel)
		if err != nil {
			return err
		}
		src := ""
		if srcRoot != "" {
			src = filepath.Join(srcRoot, clean)
		}
		if err := writeCopyFile(filepath.Join(destDir, clean), files[rel], src); err != nil {
			return err
		}
	}
	return nil
}

// writeCopyFile writes content to dest. Where the platform and filesystem
// support it, dest becomes a reflink (copy-on-write clone) of src instead.
// Any clone failure falls back to a plain copy of content.
func writeCopyFile(dest string, content FileContent, src string) error {
	if reflinkSupported() && src != "" {
		mode := content.Mode
		if mode == 0 {
			mode = 0o644
		}
		mode |= 0o200 // deployed files must stay owner-writable/editable
		if err := reflinkCopy(src, dest, mode); err == nil {
			return nil
		}
	}
	return writeDestFile(dest, content)
}

func writeDestFile(dest string, content FileContent) error {
	if info, err := os.Lstat(dest); err == nil {
		if info.IsDir() {
			return fmt.Errorf("%s is a directory", dest)
		}
		// Remove first: embedded payload files are read-only (0444), and a
		// remove-then-write also avoids writing through a stray symlink.
		if err := os.Remove(dest); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	mode := content.Mode
	if mode == 0 {
		mode = 0o644
	}
	mode |= 0o200 // deployed files must stay owner-writable/editable
	return os.WriteFile(dest, content.Data, mode)
}

// materializePayload writes the embedded payload to the on-disk payload
// store, including the composed overlay files, so Linux copies can
// reflink from real source files.
func materializePayload(p *Payload, home string) error {
	dir := payloadDir(home)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	skillsRoot := storeSkillsRoot(home)
	if err := os.RemoveAll(skillsRoot); err != nil {
		return err
	}
	if err := os.MkdirAll(skillsRoot, 0o755); err != nil {
		return err
	}
	if err := writeDestFile(storeInstructionsPath(home), p.Instructions); err != nil {
		return err
	}
	for _, name := range skillNames(p) {
		for rel, content := range p.Skills[name] {
			clean, err := cleanRelPath(rel)
			if err != nil {
				return err
			}
			if err := writeDestFile(filepath.Join(skillsRoot, name, clean), content); err != nil {
				return err
			}
		}
	}
	return materializeOverlayStore(p, home)
}

// materializeOverlayStore writes overlay content into the payload store:
// composed instructions (base plus overlay) at
// overlay/<provider>/AGENTS.md and overlay skills at
// overlay/<provider>/skills/<skill>/, so Linux copies can reflink from
// real files. Runs on reflink platforms in both embedded and --source
// mode; the store copies are regenerated on every deploy.
func materializeOverlayStore(p *Payload, home string) error {
	dir := filepath.Join(payloadDir(home), "overlay")
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, name := range p.overlayProviderNames() {
		if p.hasOverlay(name) {
			if err := writeDestFile(storeOverlayInstructionsPath(home, name), p.instructionsFor(name)); err != nil {
				return err
			}
		}
		for skill, files := range p.OverlaySkills[name] {
			for rel, content := range files {
				clean, err := cleanRelPath(rel)
				if err != nil {
					return err
				}
				dest := filepath.Join(storeOverlayDir(home, name), "skills", skill, clean)
				if err := writeDestFile(dest, content); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
