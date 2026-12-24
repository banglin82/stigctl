// Copyright (c) 2026 Bryce Anglin
// SPDX-License-Identifier: MIT

package rules

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Load reads a rules document and merges the rules of any included sub-files.
func Load(path string) (Document, error) {
	doc, err := read(path)
	if err != nil {
		return Document{}, err
	}
	if doc.Rules == nil {
		doc.Rules = map[string]Rule{}
	}

	root := filepath.Dir(path)
	visited := map[string]bool{filepath.Clean(path): true}
	var include func(from string, names []string) error
	include = func(from string, names []string) error {
		for _, name := range names {
			sub, err := includePath(root, from, name)
			if err != nil {
				return err
			}
			if visited[sub] {
				return fmt.Errorf("include cycle: %s is included more than once", sub)
			}
			visited[sub] = true

			child, err := read(sub)
			if err != nil {
				return fmt.Errorf("include %s: %w", name, err)
			}
			for id, rule := range child.Rules {
				if _, ok := doc.Rules[id]; ok {
					return fmt.Errorf("duplicate rule %s in %s", id, sub)
				}
				doc.Rules[id] = rule
			}
			if err := include(filepath.Dir(sub), child.Include); err != nil {
				return err
			}
		}
		return nil
	}
	if err := include(root, doc.Include); err != nil {
		return Document{}, err
	}

	for id, rule := range doc.Rules {
		rule.VulnID = id
		doc.Rules[id] = rule
	}

	return doc, nil
}

func read(path string) (Document, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Document{}, fmt.Errorf("read rules: %w", err)
	}

	var doc Document
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return Document{}, fmt.Errorf("parse rules: %w", err)
	}
	return doc, nil
}

// includePath resolves name against from and rejects paths that leave root.
func includePath(root, from, name string) (string, error) {
	if filepath.IsAbs(name) || filepath.VolumeName(name) != "" || (name != "" && os.IsPathSeparator(name[0])) {
		return "", fmt.Errorf("include %q must be a relative path", name)
	}
	sub := filepath.Join(from, filepath.FromSlash(name))
	rel, err := filepath.Rel(root, sub)
	if err != nil || !filepath.IsLocal(rel) {
		return "", fmt.Errorf("include %q escapes the rules directory", name)
	}
	return sub, nil
}
