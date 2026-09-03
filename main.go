package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"devcleaner/internal/cleaner"
	"devcleaner/internal/config"
	"devcleaner/internal/model"
	"devcleaner/internal/scanner"
	"devcleaner/internal/ui"
)

func main() {
	flag.Usage = ui.PrintHelp

	help := flag.Bool("help", false, "Display help manual")
	flag.BoolVar(help, "h", false, "Alias for --help")
	interactive := flag.Bool("interactive", false, "Launch interactive wizard mode")
	flag.BoolVar(interactive, "i", false, "Alias for --interactive")
	dryRun := flag.Bool("scan", false, "Scan only without deleting (dry-run)")
	flag.BoolVar(dryRun, "dry-run", false, "Alias for --scan")
	flag.BoolVar(dryRun, "s", false, "Alias for --scan")
	force := flag.Bool("y", false, "Confirm deletion without interactive prompt")
	flag.BoolVar(force, "force", false, "Alias for -y")
	all := flag.Bool("all", false, "Scan all developer stacks automatically")
	flag.BoolVar(all, "a", false, "Alias for --all")
	stackFlag := flag.String("stack", "", "Comma-separated stacks (e.g. nextjs,flutter,go)")
	projectsPath := flag.String("projects", "", "Path to projects workspace (e.g. C:\\Projects)")
	flag.StringVar(projectsPath, "p", "", "Alias for --projects")
	flag.Parse()

	if *help {
		ui.PrintHelp()
		return
	}

	ui.PrintBanner()

	selectedCategories := map[model.Category]bool{model.CategoryTemp: true}
	isInteractive := *interactive || (!*all && *stackFlag == "" && !*dryRun && !*force)

	if *all {
		for _, t := range config.GetDefaultTargets() {
			selectedCategories[t.Category] = true
		}
	} else if *stackFlag != "" {
		for _, s := range strings.Split(*stackFlag, ",") {
			selectedCategories[model.Category(strings.TrimSpace(strings.ToLower(s)))] = true
		}
	} else {
		selectedCategories = ui.PromptCategories()
	}

	// Collect targets to scan
	var targetsToScan []model.TargetItem
	for _, t := range config.GetDefaultTargets() {
		if selectedCategories[t.Category] {
			targetsToScan = append(targetsToScan, t)
		}
	}

	// Workspace project scan
	projDir := *projectsPath
	if projDir == "" && isInteractive {
		projDir = ui.PromptProjectScan()
	}

	if projDir != "" {
		if fi, err := os.Stat(projDir); err == nil && fi.IsDir() {
			fmt.Printf("Scanning project workspace at: %s ...\n", projDir)
			projArtifacts := scanner.ScanProjectDir(projDir, selectedCategories)
			targetsToScan = append(targetsToScan, projArtifacts...)
		} else {
			fmt.Printf("Warning: Projects folder '%s' not found, skipping.\n", projDir)
		}
	}

	fmt.Println("\nScanning selected targets, please wait...")
	results := scanner.ScanTargets(targetsToScan)
	actionable, totalBytes := ui.PrintResultsTable(results)

	if totalBytes == 0 || len(actionable) == 0 {
		fmt.Println("Your system is clean! No target files found.")
		return
	}

	if *dryRun {
		fmt.Println("\n[Dry-run] Scan complete. No files were deleted.")
		return
	}

	toClean := actionable
	if !*force {
		toClean = ui.PromptInteractiveAction(actionable)
		if len(toClean) == 0 {
			fmt.Println("Operation cancelled. No files deleted.")
			return
		}
		if !ui.PromptConfirm() {
			fmt.Println("Operation cancelled by user.")
			return
		}
	}

	fmt.Printf("\nCleaning %d targets...\n", len(toClean))
	cleanRes := cleaner.CleanBatch(toClean, func(target model.TargetItem, r cleaner.CleanResult) {
		fmt.Printf("  Cleaned: %s (freed %s)\n", target.Label, model.FormatSize(r.FreedBytes))
	})

	fmt.Println("\n==================================================")
	fmt.Printf("Cleanup complete! Reclaimed: %s (%d files removed)\n",
		model.FormatSize(cleanRes.FreedBytes), cleanRes.DeletedFiles)
	if cleanRes.SkippedFiles > 0 {
		fmt.Printf("(Skipped %d locked or active files)\n", cleanRes.SkippedFiles)
	}
	fmt.Println("==================================================")
}
