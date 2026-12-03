package loader

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"CodingMerchant/internal/security"
)

type ThemeMeta struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Author      string `json:"author"`
	Version     string `json:"version"`
	Description string `json:"description"`
	CSSURL      string `json:"css_url"`
}

type LanguagePack struct {
	Code    string            `json:"code"`
	Name    string            `json:"name"`
	Author  string            `json:"author"`
	Version string            `json:"version"`
	Tokens  map[string]string `json:"tokens"`
}

type LessonMeta struct {
	ID           string            `json:"id"`
	UnitID       string            `json:"unit_id"`
	PackageID    string            `json:"package_id"`
	Title        string            `json:"title"`
	TitleI18n    map[string]string `json:"title_i18n,omitempty"`
	Description  string            `json:"description"`
	Difficulty   string            `json:"difficulty"`
	Entry        string            `json:"entry"`
	UserEntry    string            `json:"user_entry,omitempty"`
	Language     string            `json:"language"`
	DefaultInput []int             `json:"default_input"`
	LineMap      map[string][]int  `json:"line_map,omitempty"`
	Tags         []string          `json:"tags,omitempty"`
}

type LessonDetail struct {
	LessonMeta
	Code     string `json:"code"`
	UserCode string `json:"user_code"`
}

type UnitInfo struct {
	ID      string       `json:"id"`
	Title   string       `json:"title"`
	Lessons []LessonMeta `json:"lessons"`
}

type CodePackage struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Language    string     `json:"language"`
	Version     string     `json:"version"`
	Author      string     `json:"author"`
	Description string     `json:"description"`
	Icon        string     `json:"icon,omitempty"`
	Color       string     `json:"color,omitempty"`
	Units       []UnitInfo `json:"units"`
	LessonCount int        `json:"lesson_count"`
}

type ExtensionMeta struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Version     string            `json:"version"`
	Author      string            `json:"author"`
	Description string            `json:"description"`
	Enabled     bool              `json:"enabled"`
	Permissions []string          `json:"permissions"`
	Hooks       map[string]string `json:"hooks"`
	ScriptURL   string            `json:"script_url"`
}

type DocumentMeta struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Summary string `json:"summary"`
	Path    string `json:"path"`
}

type DocumentDetail struct {
	DocumentMeta
	Content string `json:"content"`
}

type Loader struct {
	rootDir string
}

func New(rootDir string) *Loader {
	return &Loader{rootDir: rootDir}
}

func (l *Loader) ResourcesDir() string {
	return filepath.Join(l.rootDir, "resources")
}

// LoadThemes scans resources/themes/<ThemeName>/theme.json.
func (l *Loader) LoadThemes() ([]ThemeMeta, error) {
	dir := filepath.Join(l.ResourcesDir(), "themes")
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []ThemeMeta{}, nil
		}
		return nil, err
	}

	var themes []ThemeMeta
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		id := entry.Name()
		metaPath := filepath.Join(dir, id, "theme.json")
		cssPath := filepath.Join(dir, id, "theme.css")
		if _, err := os.Stat(cssPath); err != nil {
			continue
		}

		meta := ThemeMeta{
			ID:     id,
			Name:   id,
			CSSURL: fmt.Sprintf("/resources/themes/%s/theme.css", id),
		}
		if data, err := os.ReadFile(metaPath); err == nil {
			_ = json.Unmarshal(data, &meta)
			meta.ID = id
			if meta.Name == "" {
				meta.Name = id
			}
		}
		themes = append(themes, meta)
	}
	sort.Slice(themes, func(i, j int) bool { return themes[i].ID < themes[j].ID })
	return themes, nil
}

// LoadLanguages scans resources/languages/*.json.
func (l *Loader) LoadLanguages() ([]LanguagePack, error) {
	dir := filepath.Join(l.ResourcesDir(), "languages")
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []LanguagePack{}, nil
		}
		return nil, err
	}

	var packs []LanguagePack
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		code := strings.TrimSuffix(entry.Name(), ".json")
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			continue
		}
		var pack LanguagePack
		if err := json.Unmarshal(data, &pack); err != nil {
			continue
		}
		pack.Code = code
		if pack.Tokens == nil {
			pack.Tokens = map[string]string{}
		}
		packs = append(packs, pack)
	}
	sort.Slice(packs, func(i, j int) bool { return packs[i].Code < packs[j].Code })
	return packs, nil
}

func (l *Loader) LoadLanguage(code string) (LanguagePack, error) {
	if !security.ValidateSafeID(code) {
		return LanguagePack{}, fmt.Errorf("invalid language code")
	}
	baseDir := filepath.Join(l.ResourcesDir(), "languages")
	path := filepath.Join(baseDir, code+".json")
	if !security.ValidateWithinBase(baseDir, path) {
		return LanguagePack{}, fmt.Errorf("invalid language path")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return LanguagePack{}, err
	}
	var pack LanguagePack
	if err := json.Unmarshal(data, &pack); err != nil {
		return LanguagePack{}, err
	}
	pack.Code = code
	if pack.Tokens == nil {
		pack.Tokens = map[string]string{}
	}
	return pack, nil
}

// LoadCodePackages scans resources/codes/<pkg>/<unit>/<lesson>.
func (l *Loader) LoadCodePackages() ([]CodePackage, error) {
	dir := filepath.Join(l.ResourcesDir(), "codes")
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []CodePackage{}, nil
		}
		return nil, err
	}

	var pkgs []CodePackage
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		pkgID := entry.Name()
		pkgDir := filepath.Join(dir, pkgID)
		pkgJSONPath := filepath.Join(pkgDir, "package.json")
		raw, err := os.ReadFile(pkgJSONPath)
		if err != nil {
			continue
		}
		pkg := CodePackage{ID: pkgID}
		if err := json.Unmarshal(raw, &pkg); err != nil {
			continue
		}
		pkg.ID = pkgID
		if pkg.Name == "" {
			pkg.Name = pkgID
		}

		unitEntries, err := os.ReadDir(pkgDir)
		if err == nil {
			sort.Slice(unitEntries, func(i, j int) bool { return unitEntries[i].Name() < unitEntries[j].Name() })
			for _, uEntry := range unitEntries {
				if !uEntry.IsDir() {
					continue
				}
				unitID := uEntry.Name()
				unitDir := filepath.Join(pkgDir, unitID)
				unit := UnitInfo{
					ID:    unitID,
					Title: humanizeDirName(unitID),
				}
				// Optional unit.json override
				if uRaw, err := os.ReadFile(filepath.Join(unitDir, "unit.json")); err == nil {
					var uMeta struct {
						Title string `json:"title"`
					}
					if json.Unmarshal(uRaw, &uMeta) == nil && uMeta.Title != "" {
						unit.Title = uMeta.Title
					}
				}

				lessonEntries, err := os.ReadDir(unitDir)
				if err == nil {
					sort.Slice(lessonEntries, func(i, j int) bool { return lessonEntries[i].Name() < lessonEntries[j].Name() })
					for _, lEntry := range lessonEntries {
						if !lEntry.IsDir() {
							continue
						}
						lessonID := lEntry.Name()
						lessonPath := filepath.Join(unitDir, lessonID, "lesson.json")
						lRaw, err := os.ReadFile(lessonPath)
						if err != nil {
							continue
						}
						var lm LessonMeta
						if err := json.Unmarshal(lRaw, &lm); err != nil {
							continue
						}
						lm.ID = lessonID
						lm.UnitID = unitID
						lm.PackageID = pkgID
						if lm.Language == "" {
							lm.Language = pkg.Language
						}
						if lm.Entry == "" {
							lm.Entry = inferEntryFile(filepath.Join(unitDir, lessonID), lm.Language)
						}
						if lm.UserEntry == "" {
							lm.UserEntry = inferUserEntryFile(filepath.Join(unitDir, lessonID), lm.Language)
						}
						unit.Lessons = append(unit.Lessons, lm)
						pkg.LessonCount++
					}
				}
				if len(unit.Lessons) > 0 {
					pkg.Units = append(pkg.Units, unit)
				}
			}
		}
		if pkg.Units == nil {
			pkg.Units = []UnitInfo{}
		}
		pkgs = append(pkgs, pkg)
	}
	sort.Slice(pkgs, func(i, j int) bool { return pkgs[i].ID < pkgs[j].ID })
	return pkgs, nil
}

func (l *Loader) LoadLessonDetail(pkgID, unitID, lessonID string) (LessonDetail, error) {
	if !security.ValidateSafeID(pkgID) || !security.ValidateSafeID(unitID) || !security.ValidateSafeID(lessonID) {
		return LessonDetail{}, fmt.Errorf("invalid lesson identifier")
	}
	codesBase := filepath.Join(l.ResourcesDir(), "codes")
	lessonDir := filepath.Join(codesBase, pkgID, unitID, lessonID)
	if !security.ValidateWithinBase(codesBase, lessonDir) {
		return LessonDetail{}, fmt.Errorf("invalid lesson path")
	}
	raw, err := os.ReadFile(filepath.Join(lessonDir, "lesson.json"))
	if err != nil {
		return LessonDetail{}, err
	}
	var meta LessonMeta
	if err := json.Unmarshal(raw, &meta); err != nil {
		return LessonDetail{}, err
	}
	meta.ID = lessonID
	meta.UnitID = unitID
	meta.PackageID = pkgID

	if meta.Language == "" {
		if pkgRaw, err := os.ReadFile(filepath.Join(codesBase, pkgID, "package.json")); err == nil {
			var pkg CodePackage
			if json.Unmarshal(pkgRaw, &pkg) == nil {
				meta.Language = pkg.Language
			}
		}
	}
	if meta.Entry == "" {
		meta.Entry = inferEntryFile(lessonDir, meta.Language)
	}
	if meta.UserEntry == "" {
		meta.UserEntry = inferUserEntryFile(lessonDir, meta.Language)
	}

	codeBytes, err := os.ReadFile(filepath.Join(lessonDir, filepath.Base(meta.Entry)))
	if err != nil {
		return LessonDetail{}, err
	}

	userCode := string(codeBytes)
	if meta.UserEntry != "" {
		if uBytes, err := os.ReadFile(filepath.Join(lessonDir, filepath.Base(meta.UserEntry))); err == nil {
			userCode = string(uBytes)
		}
	}

	return LessonDetail{
		LessonMeta: meta,
		Code:       string(codeBytes),
		UserCode:   userCode,
	}, nil
}

// LoadExtensions scans resources/extensions/<ext>/extension.json.
func (l *Loader) LoadExtensions() ([]ExtensionMeta, error) {
	dir := filepath.Join(l.ResourcesDir(), "extensions")
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []ExtensionMeta{}, nil
		}
		return nil, err
	}

	var exts []ExtensionMeta
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		id := entry.Name()
		metaPath := filepath.Join(dir, id, "extension.json")
		raw, err := os.ReadFile(metaPath)
		if err != nil {
			continue
		}
		ext := ExtensionMeta{ID: id, Enabled: true}
		if err := json.Unmarshal(raw, &ext); err != nil {
			continue
		}
		ext.ID = id
		if ext.ScriptURL == "" {
			if _, err := os.Stat(filepath.Join(dir, id, "main.js")); err == nil {
				ext.ScriptURL = fmt.Sprintf("/resources/extensions/%s/main.js", id)
			}
		}
		exts = append(exts, ext)
	}
	sort.Slice(exts, func(i, j int) bool { return exts[i].ID < exts[j].ID })
	return exts, nil
}

// LoadDocuments scans resources/documents/<doc>/index.md.
func (l *Loader) LoadDocuments() ([]DocumentMeta, error) {
	dir := filepath.Join(l.ResourcesDir(), "documents")
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []DocumentMeta{}, nil
		}
		return nil, err
	}

	var docs []DocumentMeta
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		id := entry.Name()
		mdPath := filepath.Join(dir, id, "index.md")
		if _, err := os.Stat(mdPath); err != nil {
			continue
		}
		title, summary := extractMarkdownMeta(mdPath, humanizeDirName(id))
		docs = append(docs, DocumentMeta{
			ID:      id,
			Title:   title,
			Summary: summary,
			Path:    fmt.Sprintf("/resources/documents/%s/index.md", id),
		})
	}
	sort.Slice(docs, func(i, j int) bool { return docs[i].ID < docs[j].ID })
	return docs, nil
}

func (l *Loader) LoadDocument(id string) (DocumentDetail, error) {
	if !security.ValidateSafeID(id) {
		return DocumentDetail{}, fmt.Errorf("invalid document id")
	}
	docsBase := filepath.Join(l.ResourcesDir(), "documents")
	mdPath := filepath.Join(docsBase, id, "index.md")
	if !security.ValidateWithinBase(docsBase, mdPath) {
		return DocumentDetail{}, fmt.Errorf("invalid document path")
	}
	data, err := os.ReadFile(mdPath)
	if err != nil {
		return DocumentDetail{}, err
	}
	title, summary := extractMarkdownMeta(mdPath, humanizeDirName(id))
	return DocumentDetail{
		DocumentMeta: DocumentMeta{
			ID:      id,
			Title:   title,
			Summary: summary,
			Path:    fmt.Sprintf("/resources/documents/%s/index.md", id),
		},
		Content: string(data),
	}, nil
}

func humanizeDirName(s string) string {
	// Strip leading numeric prefix like "01_"
	parts := strings.SplitN(s, "_", 2)
	if len(parts) == 2 && len(parts[0]) > 0 && parts[0][0] >= '0' && parts[0][0] <= '9' {
		s = parts[1]
	}
	s = strings.ReplaceAll(s, "_", " ")
	words := strings.Fields(s)
	for i, w := range words {
		if len(w) > 0 {
			words[i] = strings.ToUpper(w[:1]) + w[1:]
		}
	}
	return strings.Join(words, " ")
}

func inferEntryFile(dir, lang string) string {
	lower := strings.ToLower(strings.TrimSpace(lang))
	candidates := []string{"main.cpp", "main.c", "main.go", "main.js", "main.py", "Main.java"}
	switch {
	case strings.Contains(lower, "c++") || lower == "cpp":
		candidates = []string{"main.cpp", "main.cc"}
	case lower == "c":
		candidates = []string{"main.c"}
	case strings.Contains(lower, "java"):
		candidates = []string{"Main.java", "main.java"}
	case strings.Contains(lower, "go"):
		candidates = []string{"main.go"}
	case strings.Contains(lower, "js") || strings.Contains(lower, "javascript"):
		candidates = []string{"main.js"}
	case strings.Contains(lower, "py"):
		candidates = []string{"main.py"}
	}
	for _, c := range candidates {
		if _, err := os.Stat(filepath.Join(dir, c)); err == nil {
			return c
		}
	}
	return candidates[0]
}

func inferUserEntryFile(dir, lang string) string {
	lower := strings.ToLower(strings.TrimSpace(lang))
	candidates := []string{"user.cpp", "user.c", "user.go", "user.js", "user.py", "Solution.java", "user.java"}
	switch {
	case strings.Contains(lower, "c++") || lower == "cpp":
		candidates = []string{"user.cpp", "user.cc"}
	case lower == "c":
		candidates = []string{"user.c"}
	case strings.Contains(lower, "java"):
		candidates = []string{"Solution.java", "user.java"}
	case strings.Contains(lower, "go"):
		candidates = []string{"user.go"}
	case strings.Contains(lower, "js") || strings.Contains(lower, "javascript"):
		candidates = []string{"user.js"}
	case strings.Contains(lower, "py"):
		candidates = []string{"user.py"}
	}
	for _, c := range candidates {
		if _, err := os.Stat(filepath.Join(dir, c)); err == nil {
			return c
		}
	}
	return ""
}

func extractMarkdownMeta(path, fallbackTitle string) (string, string) {
	f, err := os.Open(path)
	if err != nil {
		return fallbackTitle, ""
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	title := fallbackTitle
	summary := ""
	foundTitle := false
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if !foundTitle && strings.HasPrefix(line, "# ") {
			title = strings.TrimSpace(strings.TrimPrefix(line, "# "))
			foundTitle = true
			continue
		}
		if !strings.HasPrefix(line, "#") && !strings.HasPrefix(line, "```") && !strings.HasPrefix(line, "---") {
			summary = strings.TrimPrefix(line, "> ")
			if len(summary) > 120 {
				summary = summary[:120] + "..."
			}
			break
		}
	}
	return title, summary
}
