package bootstrap

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"CodingMerchant/internal/config"
	"CodingMerchant/internal/database"
)

type Report struct {
	CreatedDirs  []string
	CreatedFiles []string
}

// Ensure verifies all required directories, default configs, default resources,
// and SQLite database schema exist (self-healing startup).
func Ensure(rootDir string) (*Report, *config.Manager, *database.DB, error) {
	rep := &Report{}

	dirs := []string{
		filepath.Join(rootDir, "configs"),
		filepath.Join(rootDir, "data"),
		filepath.Join(rootDir, "data", "sandbox"),
		filepath.Join(rootDir, "libraries", "bin", "windows_amd64"),
		filepath.Join(rootDir, "libraries", "bin", "windows_arm64"),
		filepath.Join(rootDir, "libraries", "bin", "linux_amd64"),
		filepath.Join(rootDir, "libraries", "bin", "linux_arm64"),
		filepath.Join(rootDir, "libraries", "cpp"),
		filepath.Join(rootDir, "libraries", "go", "cmtracer"),
		filepath.Join(rootDir, "libraries", "web-vendor"),
		filepath.Join(rootDir, "resources", "themes", "Pure"),
		filepath.Join(rootDir, "resources", "languages"),
		filepath.Join(rootDir, "resources", "codes", "cpp_standard", "01_sorting", "01_bubble_sort"),
		filepath.Join(rootDir, "resources", "extensions", "welcome_badge"),
		filepath.Join(rootDir, "resources", "documents", "web_api"),
		filepath.Join(rootDir, "resources", "documents", "extension_api"),
		filepath.Join(rootDir, "web", "css"),
		filepath.Join(rootDir, "web", "js"),
		filepath.Join(rootDir, "web", "assets"),
	}

	for _, d := range dirs {
		if _, err := os.Stat(d); os.IsNotExist(err) {
			if err := os.MkdirAll(d, 0o755); err != nil {
				return rep, nil, nil, fmt.Errorf("create dir %s: %w", d, err)
			}
			rel, _ := filepath.Rel(rootDir, d)
			rep.CreatedDirs = append(rep.CreatedDirs, rel)
		}
	}

	cfgMgr := config.NewManager(rootDir)
	if created, err := ensureJSONIfMissing(cfgMgr.MainPath(), config.DefaultMainConfig()); err != nil {
		return rep, nil, nil, err
	} else if created {
		rep.CreatedFiles = append(rep.CreatedFiles, filepath.Join("configs", "main.json"))
	}

	if created, err := ensureJSONIfMissing(cfgMgr.LanguagesPath(), config.DefaultLanguagesConfig()); err != nil {
		return rep, nil, nil, err
	} else if created {
		rep.CreatedFiles = append(rep.CreatedFiles, filepath.Join("configs", "languages.json"))
	}

	if created, err := ensureJSONIfMissing(cfgMgr.ThemesPath(), config.DefaultThemesConfig()); err != nil {
		return rep, nil, nil, err
	} else if created {
		rep.CreatedFiles = append(rep.CreatedFiles, filepath.Join("configs", "themes.json"))
	}

	// Self-heal critical default resource files if absent
	defaults := map[string]string{
		filepath.Join("resources", "themes", "Pure", "theme.json"): `{
  "name": "Pure",
  "author": "Ciesoc",
  "version": "v1.0",
  "description": "A Pure Theme."
}
`,
		filepath.Join("resources", "codes", "cpp_standard", "package.json"): `{
  "name": "C++ Standard Algorithms",
  "language": "C++",
  "version": "v1.0",
  "author": "Ciesoc",
  "description": "Classic sorting and algorithmic thinking lessons instrumented with cm_tracer.h."
}
`,
		filepath.Join("resources", "codes", "cpp_standard", "01_sorting", "01_bubble_sort", "lesson.json"): `{
  "title": "Bubble Sort (冒泡排序)",
  "description": "Compare adjacent elements and swap if out of order.",
  "difficulty": "Beginner",
  "entry": "main.cpp",
  "language": "C++",
  "default_input": [64, 34, 25, 12, 22, 11, 90]
}
`,
	}

	for relPath, content := range defaults {
		full := filepath.Join(rootDir, relPath)
		if _, err := os.Stat(full); os.IsNotExist(err) {
			if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
				return rep, nil, nil, err
			}
			if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
				return rep, nil, nil, err
			}
			rep.CreatedFiles = append(rep.CreatedFiles, relPath)
		}
	}

	if err := cfgMgr.LoadAll(); err != nil {
		return rep, nil, nil, err
	}

	db, err := database.Open(rootDir)
	if err != nil {
		return rep, nil, nil, err
	}

	return rep, cfgMgr, db, nil
}

func ensureJSONIfMissing(path string, v any) (bool, error) {
	if _, err := os.Stat(path); err == nil {
		return false, nil
	} else if !os.IsNotExist(err) {
		return false, err
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return false, err
	}
	data = append(data, '\n')
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return false, err
	}
	return true, nil
}
