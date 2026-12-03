package cli

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"CodingMerchant/internal/bootstrap"
	"CodingMerchant/internal/config"
	"CodingMerchant/internal/database"
	"CodingMerchant/internal/loader"
)

// Run executes the companion CLI either in one-shot command mode or interactive REPL mode.
func Run(rootDir string, args []string) error {
	_, cfgMgr, db, err := bootstrap.Ensure(rootDir)
	if err != nil {
		return fmt.Errorf("bootstrap failed: %w", err)
	}
	defer db.Close()

	ldr := loader.New(rootDir)

	if len(args) > 0 {
		return dispatch(args, cfgMgr, db, ldr)
	}

	printHeader()
	printHelp()

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("cm-cli> ")
		if !scanner.Scan() {
			break
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if line == "exit" || line == "quit" || line == "q" {
			fmt.Println("Bye.")
			return nil
		}
		fields := strings.Fields(line)
		if err := dispatch(fields, cfgMgr, db, ldr); err != nil {
			fmt.Printf("[Error] %v\n", err)
		}
	}
	return scanner.Err()
}

func printHeader() {
	fmt.Println("====================================================")
	fmt.Printf(" Coding Merchant CLI (%s · Build %s)\n", config.AppChannel, config.AppBuild)
	fmt.Printf(" Platform: %s | Configs: configs/*.json | DB: data/merchant.db\n", config.PlatformArchKey())
	fmt.Println("====================================================")
}

func printHelp() {
	fmt.Println(`Commands:
  help                          Show this help message
  config show                   Display configs/main.json, languages.json, themes.json
  config set <key> <value>      Update config (e.g. server.port 7963, runtime.timeout_ms 5000, defaults.theme Pure)
  theme list                    List discovered themes
  theme use <name>              Activate a theme in configs/themes.json & main.json
  lang list                     List language packs
  lang use <code>               Activate default language (e.g. zh_cn, zh_tw, en_us)
  pkg list                      List discovered algorithm code packages
  ext list                      List discovered extensions
  ext enable <id>               Enable extension in SQLite
  ext disable <id>              Disable extension in SQLite
  db stats                      Show SQLite table counts & file size
  db history [limit]            Show recent execution runs
  db clear-history              Clear run_history table
  exit                          Quit interactive shell`)
}

func dispatch(args []string, cfgMgr *config.Manager, db *database.DB, ldr *loader.Loader) error {
	if len(args) == 0 {
		return nil
	}
	cmd := strings.ToLower(args[0])
	switch cmd {
	case "help", "-h", "--help":
		printHelp()
		return nil

	case "config":
		if len(args) < 2 || args[1] == "show" {
			out := map[string]any{
				"main":      cfgMgr.GetMain(),
				"languages": cfgMgr.GetLanguages(),
				"themes":    cfgMgr.GetThemes(),
			}
			b, _ := json.MarshalIndent(out, "", "  ")
			fmt.Println(string(b))
			return nil
		}
		if args[1] == "set" {
			if len(args) < 4 {
				return fmt.Errorf("usage: config set <key> <value>")
			}
			return setConfigKey(cfgMgr, args[2], args[3])
		}
		return fmt.Errorf("unknown config subcommand: %s", args[1])

	case "theme":
		if len(args) < 2 || args[1] == "list" {
			themes, err := ldr.LoadThemes()
			if err != nil {
				return err
			}
			active := cfgMgr.GetThemes().Active
			for _, t := range themes {
				mark := " "
				if t.ID == active {
					mark = "*"
				}
				fmt.Printf(" [%s] %-14s %s (%s)\n", mark, t.ID, t.Version, t.Author)
			}
			return nil
		}
		if args[1] == "use" && len(args) >= 3 {
			name := args[2]
			themes, _ := ldr.LoadThemes()
			found := false
			var regs []string
			for _, t := range themes {
				regs = append(regs, t.ID)
				if t.ID == name {
					found = true
				}
			}
			if !found {
				return fmt.Errorf("theme %q not found under resources/themes/", name)
			}
			tCfg := cfgMgr.GetThemes()
			tCfg.Active = name
			tCfg.Registered = regs
			if err := cfgMgr.SaveThemes(tCfg); err != nil {
				return err
			}
			mCfg := cfgMgr.GetMain()
			mCfg.Defaults.Theme = name
			if err := cfgMgr.SaveMain(mCfg); err != nil {
				return err
			}
			fmt.Printf("[OK] Active theme set to %q\n", name)
			return nil
		}
		return fmt.Errorf("usage: theme [list | use <name>]")

	case "lang":
		if len(args) < 2 || args[1] == "list" {
			langs, err := ldr.LoadLanguages()
			if err != nil {
				return err
			}
			active := cfgMgr.GetLanguages().Default
			for _, l := range langs {
				mark := " "
				if l.Code == active {
					mark = "*"
				}
				fmt.Printf(" [%s] %-8s %s (%s)\n", mark, l.Code, l.Name, l.Version)
			}
			return nil
		}
		if args[1] == "use" && len(args) >= 3 {
			code := args[2]
			if _, err := ldr.LoadLanguage(code); err != nil {
				return fmt.Errorf("language %q not found under resources/languages/", code)
			}
			lCfg := cfgMgr.GetLanguages()
			lCfg.Default = code
			if err := cfgMgr.SaveLanguages(lCfg); err != nil {
				return err
			}
			mCfg := cfgMgr.GetMain()
			mCfg.Defaults.Language = code
			if err := cfgMgr.SaveMain(mCfg); err != nil {
				return err
			}
			fmt.Printf("[OK] Default language set to %q\n", code)
			return nil
		}
		return fmt.Errorf("usage: lang [list | use <code>]")

	case "pkg":
		pkgs, err := ldr.LoadCodePackages()
		if err != nil {
			return err
		}
		for _, p := range pkgs {
			fmt.Printf(" - %-16s [%s] %s (%d units, %d lessons)\n", p.ID, p.Language, p.Name, len(p.Units), p.LessonCount)
		}
		return nil

	case "ext":
		if len(args) < 2 || args[1] == "list" {
			exts, err := ldr.LoadExtensions()
			if err != nil {
				return err
			}
			for _, e := range exts {
				enabled := e.Enabled
				if v, ok, _ := db.GetSetting("ext.enabled." + e.ID); ok {
					enabled = v == "true"
				}
				state := "disabled"
				if enabled {
					state = "enabled"
				}
				fmt.Printf(" - %-16s %-10s %s (%s)\n", e.ID, "["+state+"]", e.Name, e.Version)
			}
			return nil
		}
		if (args[1] == "enable" || args[1] == "disable") && len(args) >= 3 {
			val := "true"
			if args[1] == "disable" {
				val = "false"
			}
			if err := db.SetSetting("ext.enabled."+args[2], val); err != nil {
				return err
			}
			fmt.Printf("[OK] Extension %s -> %sd\n", args[2], args[1])
			return nil
		}
		return fmt.Errorf("usage: ext [list | enable <id> | disable <id>]")

	case "db":
		if len(args) < 2 || args[1] == "stats" {
			st, err := db.Stats()
			if err != nil {
				return err
			}
			b, _ := json.MarshalIndent(st, "", "  ")
			fmt.Println(string(b))
			return nil
		}
		if args[1] == "history" {
			limit := 15
			if len(args) >= 3 {
				if n, err := strconv.Atoi(args[2]); err == nil && n > 0 {
					limit = n
				}
			}
			hist, err := db.ListRunHistory(limit)
			if err != nil {
				return err
			}
			for _, h := range hist {
				fmt.Printf(" #%d [%s] %s/%s/%s (%s) steps=%d %dms @ %s\n",
					h.ID, h.Status, h.PackageID, h.UnitID, h.LessonID, h.Engine, h.StepCount, h.DurationMS, h.CreatedAt)
			}
			return nil
		}
		if args[1] == "clear-history" {
			if err := db.ClearRunHistory(); err != nil {
				return err
			}
			fmt.Println("[OK] Run history cleared.")
			return nil
		}
		return fmt.Errorf("usage: db [stats | history [n] | clear-history]")

	default:
		return fmt.Errorf("unknown command %q (type 'help')", cmd)
	}
}

func setConfigKey(cfgMgr *config.Manager, key, val string) error {
	mainCfg := cfgMgr.GetMain()
	switch key {
	case "server.host":
		mainCfg.Server.Host = val
	case "server.port":
		port, err := strconv.Atoi(val)
		if err != nil || port < 1 || port > 65535 {
			return fmt.Errorf("invalid port: %s", val)
		}
		mainCfg.Server.Port = port
	case "runtime.timeout_ms":
		ms, err := strconv.Atoi(val)
		if err != nil || ms < 100 {
			return fmt.Errorf("invalid timeout_ms: %s", val)
		}
		mainCfg.Runtime.TimeoutMS = ms
	case "runtime.compile_timeout_ms":
		ms, err := strconv.Atoi(val)
		if err != nil || ms < 500 {
			return fmt.Errorf("invalid compile_timeout_ms: %s", val)
		}
		mainCfg.Runtime.CompileTimeoutMS = ms
	case "runtime.max_steps":
		n, err := strconv.Atoi(val)
		if err != nil || n < 10 {
			return fmt.Errorf("invalid max_steps: %s", val)
		}
		mainCfg.Runtime.MaxSteps = n
	case "defaults.language":
		mainCfg.Defaults.Language = val
		lCfg := cfgMgr.GetLanguages()
		lCfg.Default = val
		_ = cfgMgr.SaveLanguages(lCfg)
	case "defaults.theme":
		mainCfg.Defaults.Theme = val
		tCfg := cfgMgr.GetThemes()
		tCfg.Active = val
		_ = cfgMgr.SaveThemes(tCfg)
	case "defaults.package":
		mainCfg.Defaults.Package = val
	default:
		return fmt.Errorf("unsupported config key: %s", key)
	}
	if err := cfgMgr.SaveMain(mainCfg); err != nil {
		return err
	}
	fmt.Printf("[OK] Updated %s = %s\n", key, val)
	return nil
}
