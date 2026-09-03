package ui

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"devcleaner/internal/model"
)

// PrintBanner displays the tool's header.
func PrintBanner() {
	fmt.Println("==================================================")
	fmt.Println("             devCleaner - Storage Optimizer       ")
	fmt.Println("==================================================")
	fmt.Println("Note: User and System Temp files are always scanned.")
	fmt.Println()
}

// PromptCategories asks the user which stacks to clean.
func PromptCategories() map[model.Category]bool {
	selected := map[model.Category]bool{model.CategoryTemp: true}

	fmt.Println("Select the technologies you want to scan:")
	fmt.Println("  [ 1] Next.js / Node.js / Bun (.next, node_modules, caches)")
	fmt.Println("  [ 2] Flutter / Dart (pub-cache, build, .dart_tool)")
	fmt.Println("  [ 3] Go (go-build cache, mod cache, bin)")
	fmt.Println("  [ 4] Android / Gradle (.gradle/caches, intermediates)")
	fmt.Println("  [ 5] Python (pip cache, __pycache__, .pytest_cache)")
	fmt.Println("  [ 6] Rust / Cargo (cargo cache, target/)")
	fmt.Println("  [ 7] Java / Maven (.m2 repository, target/)")
	fmt.Println("  [ 8] .NET / C# (NuGet cache, bin/, obj/)")
	fmt.Println("  [ 9] C / C++ / CMake (cmake-build-*, build/)")
	fmt.Println("  [10] IDE Caches (VS Code cache, CachedData)")
	fmt.Println("  [ A] All of the above")
	fmt.Println("  [ T] Temp files only")
	fmt.Print("\nEnter choices (e.g. '1,2,3' or 'A') [Default: A]: ")

	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(strings.ToUpper(input))

	if input == "" || input == "A" || input == "ALL" {
		selectAllCategories(selected)
		return selected
	}
	if input == "T" || input == "TEMP" {
		return selected
	}

	for _, p := range strings.Split(input, ",") {
		switch strings.TrimSpace(p) {
		case "1":
			selected[model.CategoryNextJS] = true
		case "2":
			selected[model.CategoryFlutter] = true
		case "3":
			selected[model.CategoryGo] = true
		case "4":
			selected[model.CategoryAndroid] = true
		case "5":
			selected[model.CategoryPython] = true
		case "6":
			selected[model.CategoryRust] = true
		case "7":
			selected[model.CategoryJVM] = true
		case "8":
			selected[model.CategoryDotNet] = true
		case "9":
			selected[model.CategoryCPP] = true
		case "10":
			selected[model.CategoryIDE] = true
		}
	}
	return selected
}

func selectAllCategories(m map[model.Category]bool) {
	for _, c := range []model.Category{
		model.CategoryNextJS, model.CategoryFlutter, model.CategoryGo,
		model.CategoryAndroid, model.CategoryPython, model.CategoryRust,
		model.CategoryJVM, model.CategoryDotNet, model.CategoryCPP, model.CategoryIDE,
	} {
		m[c] = true
	}
}

// PromptProjectScan asks if the user wants to scan a project folder for build artifacts.
func PromptProjectScan() string {
	fmt.Print("\nDo you want to scan project workspaces for build artifacts? (Enter path or press Enter to skip) [e.g. C:\\Projects]: ")
	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	return strings.TrimSpace(input)
}

// PrintResultsTable displays numbered targets and sizes.
func PrintResultsTable(results []model.ScanResult) ([]model.ScanResult, int64) {
	var totalBytes int64
	var actionable []model.ScanResult

	fmt.Println("\n-----------------------------------------------------------------------------------")
	fmt.Printf("%-5s %-26s %-10s %-10s %s\n", "#", "TARGET", "CATEGORY", "SIZE", "PATH")
	fmt.Println("-----------------------------------------------------------------------------------")

	idx := 1
	for _, r := range results {
		if r.SizeBytes == 0 {
			continue
		}
		actionable = append(actionable, r)
		totalBytes += r.SizeBytes
		fmt.Printf("[%2d] %-26s %-10s %-10s %s\n",
			idx, truncate(r.Target.Label, 26), r.Target.Category,
			model.FormatSize(r.SizeBytes), r.Target.Path)
		idx++
	}

	fmt.Println("-----------------------------------------------------------------------------------")
	fmt.Printf("TOTAL RECLAIMABLE SPACE: %s (%d items found)\n", model.FormatSize(totalBytes), len(actionable))
	fmt.Println("-----------------------------------------------------------------------------------")
	return actionable, totalBytes
}

// PromptInteractiveAction allows user to delete all, select individual items, or cancel.
func PromptInteractiveAction(items []model.ScanResult) []model.ScanResult {
	fmt.Println("\nInteractive Cleanup Options:")
	fmt.Println("  [A] Delete ALL listed targets")
	fmt.Println("  [S] Select specific items to delete (e.g. 1, 3, 5)")
	fmt.Println("  [C] Cancel and exit")
	fmt.Print("\nEnter choice [A/S/C] [Default: A]: ")

	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(strings.ToUpper(input))

	if input == "" || input == "A" {
		return items
	}
	if input == "C" {
		return nil
	}
	if input == "S" {
		fmt.Print("Enter item numbers separated by commas (e.g. 1, 2, 4): ")
		numInput, _ := reader.ReadString('\n')
		var chosen []model.ScanResult
		for _, part := range strings.Split(numInput, ",") {
			n, err := strconv.Atoi(strings.TrimSpace(part))
			if err == nil && n >= 1 && n <= len(items) {
				chosen = append(chosen, items[n-1])
			}
		}
		return chosen
	}
	return nil
}

// PromptConfirm asks for explicit confirmation before deleting.
func PromptConfirm() bool {
	fmt.Print("\nProceed with deletion? This cannot be undone. [y/N]: ")
	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(strings.ToLower(input))
	return input == "y" || input == "yes"
}

func truncate(s string, max int) string {
	if len(s) > max {
		return s[:max-3] + "..."
	}
	return s
}
