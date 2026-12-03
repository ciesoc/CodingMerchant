package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"

	"CodingMerchant/internal/bootstrap"
	"CodingMerchant/internal/cli"
	"CodingMerchant/internal/config"
	"CodingMerchant/internal/loader"
	"CodingMerchant/internal/runner"
	"CodingMerchant/internal/webapi"
)

const (
	ansiReset  = "\033[0m"
	ansiCyan   = "\033[36m"
	ansiBlue   = "\033[34m"
	ansiGreen  = "\033[32m"
	ansiYellow = "\033[33m"
	ansiRed    = "\033[31m"
	ansiBold   = "\033[1m"
	ansiDim    = "\033[2m"
)

func main() {
	// Support invoking companion CLI directly via subcommand: `coding-merchant cli ...`
	if len(os.Args) > 1 && os.Args[1] == "cli" {
		wd, err := os.Getwd()
		if err != nil {
			fmt.Fprintf(os.Stderr, "resolve cwd: %v\n", err)
			os.Exit(1)
		}
		if err := cli.Run(filepath.Clean(wd), os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "[Error] %v\n", err)
			os.Exit(1)
		}
		return
	}

	portFlag := flag.Int("port", 0, "Override HTTP listen port (default from configs/main.json: 7963)")
	rootFlag := flag.String("root", "", "Project workspace root directory")
	verFlag := flag.Bool("version", false, "Print version information and exit")
	flag.Parse()

	if *verFlag {
		fmt.Printf("%s (%s · Build %s) [%s/%s]\n", config.AppName, config.AppChannel, config.AppBuild, runtime.GOOS, runtime.GOARCH)
		return
	}

	rootDir := *rootFlag
	if rootDir == "" {
		wd, err := os.Getwd()
		if err != nil {
			logFatal("Failed to determine working directory: %v", err)
		}
		rootDir = wd
	}
	rootDir = filepath.Clean(rootDir)

	printBanner()

	rep, cfgMgr, db, err := bootstrap.Ensure(rootDir)
	if err != nil {
		logFatal("Bootstrap initialization failed: %v", err)
	}
	defer db.Close()

	if len(rep.CreatedDirs) > 0 || len(rep.CreatedFiles) > 0 {
		logInfo("Self-healing completed (%d dirs, %d files initialized)", len(rep.CreatedDirs), len(rep.CreatedFiles))
	} else {
		logInfo("Workspace integrity verified")
	}

	mainCfg := cfgMgr.GetMain()
	port := mainCfg.Server.Port
	if *portFlag > 0 {
		port = *portFlag
	}

	ldr := loader.New(rootDir)
	run := runner.New(rootDir, cfgMgr)

	themes, _ := ldr.LoadThemes()
	langs, _ := ldr.LoadLanguages()
	pkgs, _ := ldr.LoadCodePackages()
	exts, _ := ldr.LoadExtensions()
	docs, _ := ldr.LoadDocuments()
	toolchains := run.DetectToolchains()

	logInfo("SQLite database ready: %s", db.Path())
	logInfo("Resources loaded: %d themes, %d languages, %d code packs, %d extensions, %d docs",
		len(themes), len(langs), len(pkgs), len(exts), len(docs))

	for k, tc := range toolchains {
		if tc.Available {
			logOK("Toolchain %-6s -> %s (%s)", k, tc.Path, tc.Source)
		} else {
			logWarn("Toolchain %-6s -> not found (place in %s or PATH)", k, config.PlatformBinDir(rootDir))
		}
	}

	srv := webapi.NewServer(rootDir, cfgMgr, db, ldr, run)
	addr := fmt.Sprintf("%s:%d", mainCfg.Server.Host, port)
	httpServer := &http.Server{
		Addr:              addr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	logOK("Listening on %shttp://localhost:%d%s (bind %s)", ansiBold, port, ansiReset, addr)
	logInfo("Press Ctrl+C to stop server gracefully")

	errCh := make(chan error, 1)
	go func() {
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	select {
	case sig := <-sigCh:
		fmt.Println()
		logWarn("Received signal (%s), shutting down...", sig)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(ctx); err != nil {
			logWarn("Graceful shutdown warning: %v", err)
		}
		logInfo("Server stopped cleanly")
	case err := <-errCh:
		if err != nil {
			logFatal("HTTP server error: %v", err)
		}
	}
}

func printBanner() {
	fmt.Printf("%s%s", ansiCyan, ansiBold)
	fmt.Println(`   ______          ___                __  ___               __                __ `)
	fmt.Println(`  / ____/___  ____/ (_)___  ____ _   /  |/  /__  __________/ /_  ____ _____  / /_`)
	fmt.Println(` / /   / __ \/ __  / / __ \/ __ '/  / /|_/ / _ \/ ___/ ___/ __ \/ __ '/ __ \/ __/`)
	fmt.Println(`/ /___/ /_/ / /_/ / / / / / /_/ /  / /  / /  __/ /  / /__/ / / / /_/ / / / / /_  `)
	fmt.Println(`\____/\____/\__,_/_/_/ /_/\__, /  /_/  /_/\___/_/   \___/_/ /_/\__,_/_/ /_/\__/  `)
	fmt.Printf("                         /____/   %s%s%s · %sBuild %s%s · %s%s%s\n\n",
		ansiReset+ansiBlue+ansiBold, config.AppChannel, ansiReset,
		ansiDim, config.AppBuild, ansiReset,
		ansiGreen, config.PlatformArchKey(), ansiReset)
}

func timestamp() string {
	return time.Now().Format("15:04:05")
}

func logInfo(format string, args ...any) {
	fmt.Printf("%s[%s]%s %s[INFO]%s  "+format+"\n", append([]any{ansiDim, timestamp(), ansiReset, ansiCyan, ansiReset}, args...)...)
}

func logOK(format string, args ...any) {
	fmt.Printf("%s[%s]%s %s[READY]%s "+format+"\n", append([]any{ansiDim, timestamp(), ansiReset, ansiGreen, ansiReset}, args...)...)
}

func logWarn(format string, args ...any) {
	fmt.Printf("%s[%s]%s %s[WARN]%s  "+format+"\n", append([]any{ansiDim, timestamp(), ansiReset, ansiYellow, ansiReset}, args...)...)
}

func logFatal(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "%s[%s]%s %s[FATAL]%s "+format+"\n", append([]any{ansiDim, timestamp(), ansiReset, ansiRed, ansiReset}, args...)...)
	os.Exit(1)
}
