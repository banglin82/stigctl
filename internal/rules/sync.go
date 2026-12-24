// Copyright (c) 2026 Bryce Anglin
// SPDX-License-Identifier: MIT

package rules

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/banglin82/stigctl/internal/xccdf"
	"gopkg.in/yaml.v3"
)

func Sync(existing Document, benchmark xccdf.Benchmark) Document {
	if existing.SchemaVersion == 0 {
		existing.SchemaVersion = 1
	}
	if existing.Rules == nil {
		existing.Rules = map[string]Rule{}
	}

	next := make(map[string]Rule, len(benchmark.Rules))
	for _, source := range benchmark.Rules {
		rule, ok := existing.Rules[source.VulnID]
		if !ok {
			rule.Status = StatusManual
		}
		rule.VulnID = source.VulnID
		rule.Title = source.Title
		rule.RuleID = source.RuleID
		rule.Severity = source.Severity
		next[source.VulnID] = rule
	}
	existing.Rules = next
	return existing
}

// Save writes doc to path. With includes, rules are routed by severity into the
// cat1 (high), cat2 (medium), and cat3 (low) sub-files; the rest stay in path.
func Save(path string, doc Document) error {
	if len(doc.Include) > 0 {
		return saveSplit(path, doc)
	}
	data, err := yaml.Marshal(doc)
	if err != nil {
		return fmt.Errorf("marshal rules: %w", err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("write rules: %w", err)
	}
	return nil
}

var categorySeverity = map[string]string{"cat1": "high", "cat2": "medium", "cat3": "low"}

func saveSplit(path string, doc Document) error {
	root := filepath.Dir(path)
	master := Document{SchemaVersion: doc.SchemaVersion, Include: doc.Include, Rules: map[string]Rule{}}
	parts := make([]Document, len(doc.Include))
	files := make([]string, len(doc.Include))
	bucket := map[string]int{}
	for i, name := range doc.Include {
		file, err := includePath(root, root, name)
		if err != nil {
			return err
		}
		if file == filepath.Clean(path) {
			return fmt.Errorf("include cycle: %q includes itself", name)
		}
		if existing, err := read(file); err == nil && len(existing.Include) > 0 {
			return fmt.Errorf("cannot save %q: nested includes are not supported", name)
		}
		files[i] = file
		parts[i] = Document{SchemaVersion: doc.SchemaVersion, Rules: map[string]Rule{}}
		base := strings.ToLower(strings.TrimSuffix(filepath.Base(file), filepath.Ext(file)))
		if severity, ok := categorySeverity[base]; ok {
			bucket[severity] = i
		}
	}
	for id, rule := range doc.Rules {
		if i, ok := bucket[strings.ToLower(rule.Severity)]; ok {
			parts[i].Rules[id] = rule
		} else {
			master.Rules[id] = rule
		}
	}

	for i, part := range parts {
		if err := writeDocument(files[i], part); err != nil {
			return err
		}
	}
	return writeDocument(path, master)
}

func writeDocument(path string, doc Document) error {
	var data bytes.Buffer
	encoder := yaml.NewEncoder(&data)
	encoder.SetIndent(2)
	if err := encoder.Encode(doc); err != nil {
		return fmt.Errorf("marshal rules: %w", err)
	}
	if err := encoder.Close(); err != nil {
		return fmt.Errorf("marshal rules: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create rules directory: %w", err)
	}
	if err := os.WriteFile(path, data.Bytes(), 0o644); err != nil {
		return fmt.Errorf("write rules: %w", err)
	}
	return nil
}
