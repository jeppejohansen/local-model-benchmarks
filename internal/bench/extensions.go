package bench

import (
	"os"
	"path/filepath"
	"strings"
)

var standardExtensionAliases = []string{
	"output-repair",
	"quality-monitor",
	"skill-inject",
	"write-guard",
	"thinking-budget",
	"context-bank",
	"critical-assessor",
	"small-model-harness",
}

func StandardExtensionsFromDir(root string) string {
	root = strings.TrimSpace(root)
	if root == "" {
		return ""
	}
	var entries []string
	for _, alias := range standardExtensionAliases {
		wasm := filepath.Join(root, alias, "dist", alias+".wasm")
		if _, err := os.Stat(wasm); err == nil {
			entries = append(entries, alias+"="+wasm)
		}
	}
	return strings.Join(entries, ",")
}

func MergeExtensionEnv(explicit string, fromDir string) string {
	explicit = strings.TrimSpace(explicit)
	fromDir = strings.TrimSpace(fromDir)
	switch {
	case explicit != "" && fromDir != "":
		return explicit + "," + StandardExtensionsFromDir(fromDir)
	case explicit != "":
		return explicit
	case fromDir != "":
		return StandardExtensionsFromDir(fromDir)
	default:
		return ""
	}
}
