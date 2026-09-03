package config

import (
	"os"
	"path/filepath"
	"runtime"

	"devcleaner/internal/model"
)

// GetExtraTargets returns cache targets for Rust, JVM/Maven, .NET, and IDEs.
func GetExtraTargets() []model.TargetItem {
	home, _ := os.UserHomeDir()
	localApp := os.Getenv("LOCALAPPDATA")
	appData := os.Getenv("APPDATA")

	var targets []model.TargetItem

	// 1. Rust / Cargo
	cargoCache := filepath.Join(home, ".cargo", "registry", "cache")
	targets = append(targets, model.TargetItem{
		Key:          "cargo_cache",
		Label:        "Cargo Registry Cache",
		Path:         cargoCache,
		Category:     model.CategoryRust,
		WipeContents: false,
		Description:  "Downloaded crates.io .crate archive cache",
	})

	// 2. Java / JVM / Maven
	m2Repo := filepath.Join(home, ".m2", "repository")
	targets = append(targets, model.TargetItem{
		Key:          "m2_repo",
		Label:        "Maven Local Repository",
		Path:         m2Repo,
		Category:     model.CategoryJVM,
		WipeContents: false,
		Description:  "Downloaded Maven dependencies and plugin jars",
	})

	// 3. .NET / C# NuGet
	nugetCache := filepath.Join(home, ".nuget", "packages")
	targets = append(targets, model.TargetItem{
		Key:          "nuget_packages",
		Label:        "NuGet Global Package Cache",
		Path:         nugetCache,
		Category:     model.CategoryDotNet,
		WipeContents: false,
		Description:  "Downloaded NuGet package cache",
	})
	if runtime.GOOS == "windows" && localApp != "" {
		targets = append(targets, model.TargetItem{
			Key:          "nuget_v3_http",
			Label:        "NuGet HTTP v3 Cache",
			Path:         filepath.Join(localApp, "NuGet", "v3-cache"),
			Category:     model.CategoryDotNet,
			WipeContents: false,
			Description:  "NuGet HTTP request and index cache",
		})
	}

	// 4. IDE / Editor Caches
	if runtime.GOOS == "windows" && appData != "" {
		targets = append(targets,
			model.TargetItem{
				Key:          "vscode_cache",
				Label:        "VS Code Cache",
				Path:         filepath.Join(appData, "Code", "Cache"),
				Category:     model.CategoryIDE,
				WipeContents: true,
				Description:  "Visual Studio Code browser & render cache",
			},
			model.TargetItem{
				Key:          "vscode_cached_data",
				Label:        "VS Code CachedData",
				Path:         filepath.Join(appData, "Code", "CachedData"),
				Category:     model.CategoryIDE,
				WipeContents: true,
				Description:  "V8 bytecode and syntax cache for VS Code",
			},
		)
	} else if runtime.GOOS == "linux" {
		targets = append(targets, model.TargetItem{
			Key:          "vscode_cache",
			Label:        "VS Code Cache",
			Path:         filepath.Join(home, ".config", "Code", "Cache"),
			Category:     model.CategoryIDE,
			WipeContents: true,
			Description:  "VS Code cache on Linux",
		})
	} else if runtime.GOOS == "darwin" {
		targets = append(targets, model.TargetItem{
			Key:          "vscode_cache",
			Label:        "VS Code Cache",
			Path:         filepath.Join(home, "Library", "Caches", "com.microsoft.VSCode"),
			Category:     model.CategoryIDE,
			WipeContents: true,
			Description:  "VS Code cache on macOS",
		})
	}

	return targets
}

// ProjectArtifactNamesExtra returns project-level cleanable folders for extra stacks.
func ProjectArtifactNamesExtra(category model.Category) []string {
	switch category {
	case model.CategoryRust, model.CategoryJVM:
		return []string{"target"}
	case model.CategoryDotNet:
		return []string{"bin", "obj"}
	case model.CategoryCPP:
		return []string{"cmake-build-debug", "cmake-build-release", "cmake-build", ".cache"}
	case model.CategoryIDE:
		return []string{".idea", ".vscode/.ropeproject"}
	default:
		return []string{}
	}
}
