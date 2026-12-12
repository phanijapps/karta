package config

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"zbot/engine/einohand/lib/noclobber"
)

// migrateAgentFilesToYAML converts any legacy Markdown (.md) or non-canonical
// YAML (.yml, uppercase .YAML/.YML) files in ~/.zbot/agents/ into canonical
// `<stem>.yaml` files and archives each converted original under
// `<data>/legacy-agents/` (outside agents/ so fsnotify never watches archives
// and user bytes are never deleted).
//
// Crash-restartable: if a prior run wrote `<stem>.yaml` and crashed before
// archiving the source, a retry seeing byte-identical `<stem>.yaml` proceeds
// straight to archive the source. True conflicts (an existing `<stem>.yaml`
// with different bytes) or unparseable sources are left untouched so the
// registry surfaces them as explicit LoadErrors.
func migrateAgentFilesToYAML(ctx context.Context, paths Paths) error {
	if paths.AgentsDir == "" {
		return nil
	}
	entries, err := os.ReadDir(paths.AgentsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("config: scan legacy agents: %w", err)
	}
	archiveDir := filepath.Join(paths.DataDir, "legacy-agents")
	for _, e := range entries {
		if err := ctx.Err(); err != nil {
			return err
		}
		if e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		name := e.Name()
		ext := filepath.Ext(name)
		lowerExt := strings.ToLower(ext)
		if ext == ".yaml" {
			continue // already canonical
		}
		if lowerExt != ".md" && lowerExt != ".yml" && lowerExt != ".yaml" {
			continue
		}
		srcPath := filepath.Join(paths.AgentsDir, name)
		raw, err := os.ReadFile(srcPath)
		if err != nil {
			return fmt.Errorf("config: read legacy agent %s: %w", name, err)
		}
		var converted []byte
		if lowerExt == ".md" {
			converted, err = convertMarkdownAgentToYAML(raw)
		} else {
			converted, err = normalizeLegacyYAMLAgent(raw)
		}
		if err != nil {
			// Unparseable legacy file: leave untouched so loadAgents reports a loud LoadError.
			continue
		}
		stem := strings.TrimSuffix(name, ext)
		targetName := stem + ".yaml"
		targetPath := filepath.Join(paths.AgentsDir, targetName)
		if existing, rerr := os.ReadFile(targetPath); rerr == nil {
			if !bytes.Equal(existing, converted) {
				// Conflict with an independent .yaml file: leave both intact.
				continue
			}
			// Identical bytes (crash after write, before archive): finish archiving.
		} else if !os.IsNotExist(rerr) {
			return fmt.Errorf("config: check %s: %w", targetPath, rerr)
		} else {
			if _, ierr := noclobber.InstallFile(paths.AgentsDir, targetName, converted); ierr != nil {
				if noclobber.IsExist(ierr) {
					continue
				}
				return fmt.Errorf("config: migrate %s: %w", name, ierr)
			}
		}
		if err := archiveLegacyAgent(srcPath, archiveDir, name); err != nil {
			return fmt.Errorf("config: archive legacy agent %s: %w", name, err)
		}
	}
	return nil
}

// archiveLegacyAgent moves srcPath into archiveDir without ever clobbering an
// existing archived file.
func archiveLegacyAgent(srcPath, archiveDir, baseName string) error {
	if err := os.MkdirAll(archiveDir, 0o755); err != nil {
		return err
	}
	dst := filepath.Join(archiveDir, baseName)
	err := noclobber.Move(srcPath, dst)
	if err == nil {
		return nil
	}
	if !noclobber.IsExist(err) {
		return err
	}
	ext := filepath.Ext(baseName)
	stem := strings.TrimSuffix(baseName, ext)
	alt := filepath.Join(archiveDir, fmt.Sprintf("%s-%d%s", stem, time.Now().UnixNano(), ext))
	return noclobber.Move(srcPath, alt)
}

func convertMarkdownAgentToYAML(raw []byte) ([]byte, error) {
	fm, body, ok := splitAgentFrontmatter(string(raw))
	if !ok {
		return nil, fmt.Errorf("no YAML frontmatter")
	}
	doc, err := decodeSingleYAMLMapping([]byte(fm))
	if err != nil {
		return nil, err
	}
	mapping := doc.Content[0]
	hasName := false
	hasSystemPrompt := false
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		switch mapping.Content[i].Value {
		case "name":
			if strings.TrimSpace(mapping.Content[i+1].Value) != "" {
				hasName = true
			}
		case "system_prompt":
			if strings.TrimSpace(mapping.Content[i+1].Value) != "" {
				hasSystemPrompt = true
			}
		}
	}
	if !hasName {
		return nil, fmt.Errorf("missing agent name")
	}
	body = strings.TrimSpace(body)
	if body != "" && !hasSystemPrompt {
		style := yaml.Style(0)
		val := body
		if strings.Contains(body, "\n") {
			style = yaml.LiteralStyle
			val = body + "\n"
		}
		mapping.Content = append(mapping.Content,
			&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "system_prompt"},
			&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: val, Style: style},
		)
	}
	return encodeYAMLNode(doc)
}

func normalizeLegacyYAMLAgent(raw []byte) ([]byte, error) {
	doc, err := decodeSingleYAMLMapping(raw)
	if err != nil {
		return nil, err
	}
	mapping := doc.Content[0]
	hasName := false
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == "name" && strings.TrimSpace(mapping.Content[i+1].Value) != "" {
			hasName = true
			break
		}
	}
	if !hasName {
		return nil, fmt.Errorf("missing agent name")
	}
	return encodeYAMLNode(doc)
}

func decodeSingleYAMLMapping(raw []byte) (*yaml.Node, error) {
	var doc yaml.Node
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	if err := dec.Decode(&doc); err != nil {
		return nil, err
	}
	var extra yaml.Node
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("multiple YAML documents")
	}
	if doc.Kind != yaml.DocumentNode || len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, fmt.Errorf("expected YAML mapping")
	}
	return &doc, nil
}

func encodeYAMLNode(doc *yaml.Node) ([]byte, error) {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(doc); err != nil {
		_ = enc.Close()
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func splitAgentFrontmatter(raw string) (fm, body string, ok bool) {
	s := strings.ReplaceAll(raw, "\r\n", "\n")
	if !strings.HasPrefix(s, "---\n") {
		return "", raw, false
	}
	rest := s[4:]
	if idx := strings.Index(rest, "\n---\n"); idx >= 0 {
		return rest[:idx], rest[idx+5:], true
	}
	if strings.HasSuffix(rest, "\n---") {
		return rest[:len(rest)-4], "", true
	}
	return "", raw, false
}
