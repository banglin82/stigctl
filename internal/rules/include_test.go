// Copyright (c) 2026 Bryce Anglin
// SPDX-License-Identifier: MIT

package rules

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/banglin82/stigctl/internal/xccdf"
)

const splitMaster = `schema_version: 1
include:
  - rules/cat1.yaml
  - rules/cat2.yaml
  - rules/cat3.yaml
`

func writeRules(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, content := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return filepath.Join(root, "rules.yaml")
}

func oneRule(id, severity string) string {
	return "schema_version: 1\nrules:\n  " + id + ":\n    severity: " + severity + "\n    status: automated\n"
}

func splitFiles() map[string]string {
	return map[string]string{
		"rules.yaml":      splitMaster,
		"rules/cat1.yaml": oneRule("V-1", "high"),
		"rules/cat2.yaml": oneRule("V-2", "medium"),
		"rules/cat3.yaml": oneRule("V-3", "low"),
	}
}

func TestLoadIncludes(t *testing.T) {
	doc, err := Load(writeRules(t, splitFiles()))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(doc.Include) != 3 || len(doc.Rules) != 3 {
		t.Fatalf("Load() = %d includes, %d rules", len(doc.Include), len(doc.Rules))
	}
	for id, rule := range doc.Rules {
		if rule.VulnID != id {
			t.Errorf("rule %s VulnID = %q", id, rule.VulnID)
		}
	}
}

func TestLoadIncludeErrors(t *testing.T) {
	absolute := filepath.ToSlash(filepath.Join(t.TempDir(), "cat1.yaml"))
	include := func(name string) string { return "schema_version: 1\ninclude: ['" + name + "']\n" }
	for name, tc := range map[string]struct {
		files map[string]string
		want  string
	}{
		"traversal":   {map[string]string{"rules.yaml": include("../outside.yaml")}, "escapes"},
		"nested up":   {map[string]string{"rules.yaml": include("rules/a.yaml"), "rules/a.yaml": include("../../x.yaml")}, "escapes"},
		"absolute":    {map[string]string{"rules.yaml": include(absolute)}, "relative path"},
		"rooted":      {map[string]string{"rules.yaml": include("/etc/rules.yaml")}, "relative path"},
		"missing":     {map[string]string{"rules.yaml": include("rules/none.yaml")}, "read rules"},
		"self cycle":  {map[string]string{"rules.yaml": include("rules.yaml")}, "include cycle"},
		"cycle":       {map[string]string{"rules.yaml": include("a.yaml"), "a.yaml": include("b.yaml"), "b.yaml": include("a.yaml")}, "include cycle"},
		"dup include": {map[string]string{"rules.yaml": "include: [a.yaml, b.yaml]\n", "a.yaml": oneRule("V-9", "high"), "b.yaml": oneRule("V-9", "low")}, "duplicate rule V-9"},
		"dup master":  {map[string]string{"rules.yaml": oneRule("V-9", "high") + "include: [a.yaml]\n", "a.yaml": oneRule("V-9", "high")}, "duplicate rule V-9"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := Load(writeRules(t, tc.files))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Load() error = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestSyncSaveLoadKeepsSplitFiles(t *testing.T) {
	path := writeRules(t, splitFiles())
	doc, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	synced := Sync(doc, xccdf.Benchmark{Rules: []xccdf.Rule{
		{VulnID: "V-1", Severity: "high"},
		{VulnID: "V-2", Severity: "low"},
		{VulnID: "V-4", Severity: "medium"},
		{VulnID: "V-5", Severity: "unknown"},
	}})
	if err := Save(path, synced); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	for file, want := range map[string]string{"rules.yaml": "V-5", "rules/cat1.yaml": "V-1", "rules/cat2.yaml": "V-4", "rules/cat3.yaml": "V-2"} {
		part, err := read(filepath.Join(filepath.Dir(path), filepath.FromSlash(file)))
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := part.Rules[want]; !ok || len(part.Rules) != 1 {
			t.Errorf("%s rules = %v, want only %s", file, part.Rules, want)
		}
	}
	reloaded, err := Load(path)
	if err != nil {
		t.Fatalf("reload error = %v", err)
	}
	if len(reloaded.Include) != 3 || len(reloaded.Rules) != 4 || reloaded.Rules["V-2"].Status != StatusAutomated {
		t.Fatalf("reloaded = %+v", reloaded)
	}
}

func TestSaveSplitCreatesDirectoriesAndOmitsEmptyMasterRules(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rules.yaml")
	doc := Document{SchemaVersion: 1, Include: []string{"rules/cat1.yaml"}, Rules: map[string]Rule{"V-1": {Severity: "high"}}}
	if err := Save(path, doc); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	master, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(master), "rules:") {
		t.Fatalf("master contains inline rules:\n%s", master)
	}
	if reloaded, err := Load(path); err != nil || len(reloaded.Rules) != 1 {
		t.Fatalf("reload = %v, %v", reloaded, err)
	}

	doc.Include = []string{"../cat1.yaml"}
	if err := Save(path, doc); err == nil || !strings.Contains(err.Error(), "escapes") {
		t.Fatalf("Save() traversal error = %v", err)
	}
}
