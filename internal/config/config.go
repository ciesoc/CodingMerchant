package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
)

const (
	AppName     = "Coding Merchant"
	AppChannel  = "Alpha"
	AppBuild    = "20261203"
	AppTag      = "v20261203 - Alpha"
	DefaultPort = 7963
)

type AppConfig struct {
	Name    string `json:"name"`
	Channel string `json:"channel"`
	Build   string `json:"build"`
}

type ServerConfig struct {
	Host string `json:"host"`
	Port int    `json:"port"`
}

type RuntimeConfig struct {
	TimeoutMS        int    `json:"timeout_ms"`
	CompileTimeoutMS int    `json:"compile_timeout_ms"`
	MaxSteps         int    `json:"max_steps"`
	MaxOutputBytes   int    `json:"max_output_bytes"`
	SandboxDir       string `json:"sandbox_dir"`
}

type DeveloperFeatures struct {
	UnderlyingCode    bool `json:"underlying_code"`
	GeneralSandbox    bool `json:"general_sandbox"`
	SQLiteMaintenance bool `json:"sqlite_maintenance"`
	CustomSecurity    bool `json:"custom_security"`
}

type SecurityConfig struct {
	Enabled      bool   `json:"enabled"`
	PlanA        bool   `json:"plan_a"`
	PlanB        bool   `json:"plan_b"`
	PasswordHash string `json:"password_hash,omitempty"`
	SessionKey   string `json:"session_key,omitempty"`
}

type NetworkConfig struct {
	Mode               string `json:"mode"`                 // "online" | "offline"
	ProxyType          string `json:"proxy_type"`           // "none" | "http" | "socks5"
	ProxyURL           string `json:"proxy_url"`            // e.g. http://127.0.0.1:7890
	GitHubReverseProxy string `json:"github_reverse_proxy"` // default https://ghfast.top/
}

type DefaultsConfig struct {
	Language          string            `json:"language"`
	Theme             string            `json:"theme"`
	Package           string            `json:"package"`
	UserName          string            `json:"user_name,omitempty"`
	DeveloperMode     bool              `json:"developer_mode"`
	DeveloperFeatures DeveloperFeatures `json:"developer_features"`
}

type MainConfig struct {
	Initialized bool           `json:"initialized"`
	App         AppConfig      `json:"app"`
	Server      ServerConfig   `json:"server"`
	Runtime     RuntimeConfig  `json:"runtime"`
	Defaults    DefaultsConfig `json:"defaults"`
	Network     NetworkConfig  `json:"network"`
	Security    SecurityConfig `json:"security"`
}

// Sanitized returns a copy safe for JSON API serialization without secret hashes/keys.
func (c MainConfig) Sanitized() MainConfig {
	c.Security.PasswordHash = ""
	c.Security.SessionKey = ""
	return c
}

type LanguagesConfig struct {
	Supported []string `json:"supported"`
	Default   string   `json:"default"`
}

type ThemesConfig struct {
	Active     string   `json:"active"`
	Registered []string `json:"registered"`
}

// DefaultMainConfig returns the canonical default main.json configuration.
func DefaultMainConfig() MainConfig {
	return MainConfig{
		Initialized: false,
		App: AppConfig{
			Name:    AppName,
			Channel: AppChannel,
			Build:   AppBuild,
		},
		Server: ServerConfig{
			Host: "0.0.0.0",
			Port: DefaultPort,
		},
		Runtime: RuntimeConfig{
			TimeoutMS:        5000,
			CompileTimeoutMS: 10000,
			MaxSteps:         2000,
			MaxOutputBytes:   262144,
			SandboxDir:       "data/sandbox",
		},
		Defaults: DefaultsConfig{
			Language:      "zh_cn",
			Theme:         "Pure",
			Package:       "cpp_standard",
			DeveloperMode: false,
			DeveloperFeatures: DeveloperFeatures{
				UnderlyingCode:    true,
				GeneralSandbox:    true,
				SQLiteMaintenance: true,
				CustomSecurity:    false,
			},
		},
		Network: NetworkConfig{
			Mode:               "online",
			ProxyType:          "none",
			ProxyURL:           "",
			GitHubReverseProxy: "https://ghfast.top/",
		},
		Security: SecurityConfig{
			Enabled: true,
			PlanA:   true,
			PlanB:   true,
		},
	}
}

// DefaultLanguagesConfig returns the canonical default languages.json configuration.
func DefaultLanguagesConfig() LanguagesConfig {
	return LanguagesConfig{
		Supported: []string{"zh_cn", "zh_tw", "en_us"},
		Default:   "zh_cn",
	}
}

// DefaultThemesConfig returns the canonical default themes.json configuration.
func DefaultThemesConfig() ThemesConfig {
	return ThemesConfig{
		Active:     "Pure",
		Registered: []string{"Pure"},
	}
}

// PlatformArchKey returns "<GOOS>_<GOARCH>" for architecture-specific directories.
func PlatformArchKey() string {
	return fmt.Sprintf("%s_%s", runtime.GOOS, runtime.GOARCH)
}

// PlatformBinDir returns the architecture-specific toolchain directory under libraries/bin.
func PlatformBinDir(rootDir string) string {
	return filepath.Join(rootDir, "libraries", "bin", PlatformArchKey())
}

// ExecutableName appends ".exe" on Windows platforms.
func ExecutableName(base string) string {
	if runtime.GOOS == "windows" {
		if filepath.Ext(base) != ".exe" {
			return base + ".exe"
		}
	}
	return base
}

// Manager provides thread-safe access to configs/*.json.
type Manager struct {
	mu        sync.RWMutex
	rootDir   string
	mainCfg   MainConfig
	langsCfg  LanguagesConfig
	themesCfg ThemesConfig
}

func NewManager(rootDir string) *Manager {
	return &Manager{
		rootDir:   rootDir,
		mainCfg:   DefaultMainConfig(),
		langsCfg:  DefaultLanguagesConfig(),
		themesCfg: DefaultThemesConfig(),
	}
}

func (m *Manager) ConfigsDir() string {
	return filepath.Join(m.rootDir, "configs")
}

func (m *Manager) MainPath() string {
	return filepath.Join(m.ConfigsDir(), "main.json")
}

func (m *Manager) LanguagesPath() string {
	return filepath.Join(m.ConfigsDir(), "languages.json")
}

func (m *Manager) ThemesPath() string {
	return filepath.Join(m.ConfigsDir(), "themes.json")
}

// LoadAll reads all configuration files from configs/.
func (m *Manager) LoadAll() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.mainCfg = DefaultMainConfig()
	if err := readJSONFile(m.MainPath(), &m.mainCfg); err != nil {
		return fmt.Errorf("load main.json: %w", err)
	}
	if m.mainCfg.Server.Port <= 0 {
		m.mainCfg.Server.Port = DefaultPort
	}
	if m.mainCfg.Runtime.TimeoutMS <= 0 {
		m.mainCfg.Runtime.TimeoutMS = 5000
	}
	if m.mainCfg.Runtime.CompileTimeoutMS <= 0 {
		m.mainCfg.Runtime.CompileTimeoutMS = 10000
	}
	if m.mainCfg.Runtime.MaxSteps <= 0 {
		m.mainCfg.Runtime.MaxSteps = 2000
	}
	if m.mainCfg.Runtime.MaxOutputBytes <= 0 {
		m.mainCfg.Runtime.MaxOutputBytes = 262144
	}
	if m.mainCfg.Runtime.SandboxDir == "" {
		m.mainCfg.Runtime.SandboxDir = "data/sandbox"
	}

	if err := readJSONFile(m.LanguagesPath(), &m.langsCfg); err != nil {
		return fmt.Errorf("load languages.json: %w", err)
	}
	if err := readJSONFile(m.ThemesPath(), &m.themesCfg); err != nil {
		return fmt.Errorf("load themes.json: %w", err)
	}
	return nil
}

func (m *Manager) GetMain() MainConfig {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.mainCfg
}

func (m *Manager) SaveMain(cfg MainConfig) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := writeJSONAtomic(m.MainPath(), cfg); err != nil {
		return err
	}
	m.mainCfg = cfg
	return nil
}

func (m *Manager) GetLanguages() LanguagesConfig {
	m.mu.RLock()
	defer m.mu.RUnlock()
	cp := m.langsCfg
	cp.Supported = append([]string(nil), m.langsCfg.Supported...)
	return cp
}

func (m *Manager) SaveLanguages(cfg LanguagesConfig) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := writeJSONAtomic(m.LanguagesPath(), cfg); err != nil {
		return err
	}
	m.langsCfg = cfg
	return nil
}

func (m *Manager) GetThemes() ThemesConfig {
	m.mu.RLock()
	defer m.mu.RUnlock()
	cp := m.themesCfg
	cp.Registered = append([]string(nil), m.themesCfg.Registered...)
	return cp
}

func (m *Manager) SaveThemes(cfg ThemesConfig) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := writeJSONAtomic(m.ThemesPath(), cfg); err != nil {
		return err
	}
	m.themesCfg = cfg
	return nil
}

func readJSONFile(path string, target any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, target)
}

func writeJSONAtomic(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
