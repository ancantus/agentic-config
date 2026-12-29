package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

func symlinkMode() bool { return runtime.GOOS != "windows" }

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
	if symlinkMode() && p.embedded() {
		if err := materializePayload(p, home); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
	} else if symlinkMode() && p.hasAnyOverlay() {
		if err := materializeOverlays(p, home); err != nil {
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
		if p.hasOverlay(name) {
			note = " (with overlay)"
		}
		fmt.Printf("%s: deployed instructions%s + %d skill(s)\n", name, note, len(p.Skills))
	}
	if failures > 0 {
		return 1
	}
	return 0
}

func deployProvider(p *Payload, name, home string, manifest *Manifest) error {
	pr := p.Providers[name]
	instrSrc := p.instructionsSourcePath(name, home)
	skillsSrcRoot := p.skillsSourceRoot(home)

	dest := pr.instructionsDest(home)
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	if symlinkMode() {
		if err := ensureSymlink(instrSrc, dest); err != nil {
			return err
		}
	} else {
		if err := writeDestFile(dest, p.instructionsFor(name)); err != nil {
			return err
		}
	}

	skillsDir := pr.skillsDest(home)
	if err := os.MkdirAll(skillsDir, 0o755); err != nil {
		return err
	}
	current := skillNames(p)
	for _, skill := range current {
		skillDest := filepath.Join(skillsDir, skill)
		if symlinkMode() {
			if err := ensureSymlink(filepath.Join(skillsSrcRoot, skill), skillDest); err != nil {
				return err
			}
		} else {
			if err := copySkill(p.Skills[skill], skillDest); err != nil {
				return err
			}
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

func copySkill(files map[string]FileContent, destDir string) error {
	if info, err := os.Lstat(destDir); err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			if err := os.Remove(destDir); err != nil {
				return err
			}
		} else if !info.IsDir() {
			if err := os.Remove(destDir); err != nil {
				return err
			}
		}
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
		// Skill file relpaths come from the payload walk; refuse escapes.
		clean := filepath.Clean(filepath.FromSlash(rel))
		if clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
			return fmt.Errorf("skill file %q escapes its directory", rel)
		}
		if err := writeDestFile(filepath.Join(destDir, clean), files[rel]); err != nil {
			return err
		}
	}
	return nil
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

func ensureSymlink(src, dest string) error {
	if info, err := os.Lstat(dest); err == nil {
		if info.IsDir() {
			return fmt.Errorf("%s is a directory", dest)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			target, err := os.Readlink(dest)
			if err == nil {
				if !filepath.IsAbs(target) {
					target = filepath.Join(filepath.Dir(dest), target)
				}
				if filepath.Clean(target) == filepath.Clean(src) {
					return nil
				}
			}
		}
		if err := os.Remove(dest); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	return os.Symlink(src, dest)
}

// materializePayload writes the embedded payload to the on-disk payload
// store so provider files can symlink to real files.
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
			clean := filepath.Clean(filepath.FromSlash(rel))
			if clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
				return fmt.Errorf("skill file %q escapes its directory", rel)
			}
			if err := writeDestFile(filepath.Join(skillsRoot, name, clean), content); err != nil {
				return err
			}
		}
	}
	return materializeOverlays(p, home)
}

// materializeOverlays writes the composed instructions (base plus overlay)
// for each overlay provider into the payload store, so provider files can
// symlink to real files. Runs in both embedded and --source mode on symlink
// platforms; the store copy is regenerated on every deploy.
func materializeOverlays(p *Payload, home string) error {
	dir := filepath.Join(payloadDir(home), "overlays")
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, name := range overlayNames(p.Overlays) {
		if !p.hasOverlay(name) {
			continue
		}
		if err := writeDestFile(storeOverlayInstructionsPath(home, name), p.instructionsFor(name)); err != nil {
			return err
		}
	}
	return nil
}
