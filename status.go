package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

type statusRow struct {
	provider string
	artifact string
	status   string // in-sync | missing | drifted
	detail   string
}

func runStatus(p *Payload, names []string, home string) int {
	manifest, err := loadManifest(home)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	var rows []statusRow
	for _, name := range names {
		pr := p.Providers[name]
		rows = append(rows, checkInstructions(p, name, pr, home))
		for _, skill := range skillNames(p) {
			rows = append(rows, checkSkill(p, name, skill, pr, home))
		}
		for _, old := range manifest.Providers[name].Skills {
			if _, ok := p.Skills[old]; !ok {
				rows = append(rows, statusRow{name, "skill:" + old, "drifted",
					"managed skill removed from payload; redeploy to delete"})
			}
		}
	}
	printStatusTable(rows)
	for _, r := range rows {
		if r.status != "in-sync" {
			return 1
		}
	}
	return 0
}

func printStatusTable(rows []statusRow) {
	headers := []string{"PROVIDER", "ARTIFACT", "STATUS", "DETAIL"}
	cells := make([][]string, len(rows))
	for i, r := range rows {
		cells[i] = []string{r.provider, r.artifact, r.status, r.detail}
	}
	widths := []int{len(headers[0]), len(headers[1]), len(headers[2])}
	for _, c := range cells {
		for i := 0; i < 3; i++ {
			if len(c[i]) > widths[i] {
				widths[i] = len(c[i])
			}
		}
	}
	printRow := func(c []string) {
		fmt.Printf("%-*s  %-*s  %-*s  %s\n", widths[0], c[0], widths[1], c[1], widths[2], c[2], c[3])
	}
	printRow(headers)
	for _, c := range cells {
		printRow(c)
	}
}

func resolveLink(dest string) (target string, isLink bool) {
	target, err := os.Readlink(dest)
	if err != nil {
		return "", false
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(filepath.Dir(dest), target)
	}
	return filepath.Clean(target), true
}

func checkInstructions(p *Payload, name string, pr Provider, home string) statusRow {
	row := statusRow{provider: name, artifact: "instructions"}
	dest := pr.instructionsDest(home)
	info, err := os.Lstat(dest)
	if err != nil {
		if os.IsNotExist(err) {
			row.status = "missing"
			row.detail = "not deployed"
			return row
		}
		row.status, row.detail = "drifted", err.Error()
		return row
	}
	if info.IsDir() {
		row.status, row.detail = "drifted", dest+" is a directory"
		return row
	}
	data, err := os.ReadFile(dest)
	if err != nil {
		row.status, row.detail = "drifted", "unreadable (broken symlink?): "+err.Error()
		return row
	}
	if !bytes.Equal(data, p.Instructions.Data) {
		row.status, row.detail = "drifted", "content differs from payload"
		return row
	}
	if symlinkMode() {
		expected, _ := payloadSourcePaths(p, home)
		if info.Mode()&os.ModeSymlink == 0 {
			row.status, row.detail = "drifted", "regular file; expected symlink to "+expected
			return row
		}
		target, _ := resolveLink(dest)
		if target != filepath.Clean(expected) {
			row.status, row.detail = "drifted", fmt.Sprintf("symlink to %s; expected %s", target, expected)
			return row
		}
		row.status, row.detail = "in-sync", "symlink -> "+expected
		return row
	}
	row.status, row.detail = "in-sync", "copy matches payload"
	return row
}

func checkSkill(p *Payload, name, skill string, pr Provider, home string) statusRow {
	row := statusRow{provider: name, artifact: "skill:" + skill}
	dest := filepath.Join(pr.skillsDest(home), skill)
	info, err := os.Lstat(dest)
	if err != nil {
		if os.IsNotExist(err) {
			row.status = "missing"
			row.detail = "not deployed"
			return row
		}
		row.status, row.detail = "drifted", err.Error()
		return row
	}
	if !info.IsDir() && info.Mode()&os.ModeSymlink == 0 {
		row.status, row.detail = "drifted", dest+" is not a directory"
		return row
	}
	walkRoot := dest
	if info.Mode()&os.ModeSymlink != 0 {
		if target, ok := resolveLink(dest); ok {
			walkRoot = target
		}
	}
	deployed, err := hashTree(walkRoot)
	if err != nil {
		row.status, row.detail = "drifted", "unreadable (broken symlink?): "+err.Error()
		return row
	}
	want := map[string]string{}
	for rel, content := range p.Skills[skill] {
		want[filepath.ToSlash(rel)] = hashBytes(content.Data)
	}
	if detail, same := compareHashes(want, deployed); !same {
		row.status, row.detail = "drifted", detail
		return row
	}
	if symlinkMode() {
		_, skillsRoot := payloadSourcePaths(p, home)
		expected := filepath.Join(skillsRoot, skill)
		if info.Mode()&os.ModeSymlink == 0 {
			row.status, row.detail = "drifted", "real directory; expected symlink to "+expected
			return row
		}
		target, _ := resolveLink(dest)
		if target != filepath.Clean(expected) {
			row.status, row.detail = "drifted", fmt.Sprintf("symlink to %s; expected %s", target, expected)
			return row
		}
		row.status, row.detail = "in-sync", "symlink -> "+expected
		return row
	}
	row.status, row.detail = "in-sync", "copy matches payload"
	return row
}

func hashBytes(b []byte) string {
	return fmt.Sprintf("%x", sha256.Sum256(b))
}

func hashTree(root string) (map[string]string, error) {
	hashes := map[string]string{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("%s is not a regular file", path)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		hashes[filepath.ToSlash(rel)] = hashBytes(data)
		return nil
	})
	return hashes, err
}

func compareHashes(want, got map[string]string) (string, bool) {
	keys := map[string]bool{}
	for k := range want {
		keys[k] = true
	}
	for k := range got {
		keys[k] = true
	}
	sorted := make([]string, 0, len(keys))
	for k := range keys {
		sorted = append(sorted, k)
	}
	sort.Strings(sorted)
	for _, k := range sorted {
		w, wok := want[k]
		g, gok := got[k]
		switch {
		case !gok:
			return k + " missing in deployed copy", false
		case !wok:
			return k + " extra in deployed copy", false
		case w != g:
			return k + " differs from payload", false
		}
	}
	return "", true
}
