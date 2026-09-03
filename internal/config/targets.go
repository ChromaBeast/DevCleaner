package config

import (
	"os"
	"path/filepath"
	"runtime"

	"devcleaner/internal/model"
)

// GetDefaultTargets returns a list of standard cache & temp targets for the current OS.
func GetDefaultTargets() []model.TargetItem {
	home, _ := os.UserHomeDir()
	localApp := os.Getenv("LOCALAPPDATA")
	userTemp := os.TempDir()

	targets := []model.TargetItem{
		// 1. Universal Temp (Always included)
		{
			Key:          "user_temp",
			Label:        "User Temp Directory",
			Path:         userTemp,
			Category:     model.CategoryTemp,
			WipeContents: true,
			Description:  "Application temp dumps, crash logs, and transient files",
		},
	}

	if runtime.GOOS == "windows" {
		targets = append(targets, model.TargetItem{
			Key:          "win_temp",
			Label:        "Windows System Temp",
			Path:         `C:\Windows\Temp`,
			Category:     model.CategoryTemp,
			WipeContents: true,
			Description:  "Operating system temporary files",
		})
	} else {
		targets = append(targets, model.TargetItem{
			Key:          "sys_temp",
			Label:        "System /var/tmp",
			Path:         "/var/tmp",
			Category:     model.CategoryTemp,
			WipeContents: true,
			Description:  "System temporary files",
		})
	}

	// 2. NextJS / Node / Bun Caches
	bunCache := filepath.Join(home, ".bun", "install", "cache")
	npmCache := filepath.Join(home, ".npm")
	pnpmStore := filepath.Join(home, ".local", "share", "pnpm", "store")
	yarnCache := filepath.Join(home, ".cache", "yarn")

	if runtime.GOOS == "windows" && localApp != "" {
		npmCache = filepath.Join(localApp, "npm-cache")
		pnpmStore = filepath.Join(localApp, "pnpm")
		yarnCache = filepath.Join(localApp, "Yarn")
	}

	targets = append(targets,
		model.TargetItem{
			Key:          "bun_cache",
			Label:        "Bun Package Cache",
			Path:         bunCache,
			Category:     model.CategoryNextJS,
			WipeContents: false,
			Description:  "Cached bun package downloads",
		},
		model.TargetItem{
			Key:          "npm_cache",
			Label:        "NPM Global Cache",
			Path:         npmCache,
			Category:     model.CategoryNextJS,
			WipeContents: false,
			Description:  "Global npm tarballs and metadata",
		},
		model.TargetItem{
			Key:          "pnpm_store",
			Label:        "PNPM Store",
			Path:         pnpmStore,
			Category:     model.CategoryNextJS,
			WipeContents: false,
			Description:  "Unpruned pnpm content-addressable store",
		},
		model.TargetItem{
			Key:          "yarn_cache",
			Label:        "Yarn Cache",
			Path:         yarnCache,
			Category:     model.CategoryNextJS,
			WipeContents: false,
			Description:  "Cached yarn package tarballs",
		},
	)

	// 3. Flutter & Dart Caches
	pubCache := filepath.Join(home, ".pub-cache")
	if runtime.GOOS == "windows" && localApp != "" {
		pubCache = filepath.Join(localApp, "Pub", "Cache")
	}
	targets = append(targets, model.TargetItem{
		Key:          "pub_cache",
		Label:        "Flutter / Dart Pub Cache",
		Path:         pubCache,
		Category:     model.CategoryFlutter,
		WipeContents: false,
		Description:  "Downloaded pub.dev package archives",
	})

	// 4. Go Build & Module Cache
	goBuild := filepath.Join(home, ".cache", "go-build")
	if runtime.GOOS == "windows" && localApp != "" {
		goBuild = filepath.Join(localApp, "go-build")
	}
	gopath := os.Getenv("GOPATH")
	if gopath == "" {
		gopath = filepath.Join(home, "go")
	}
	goMod := filepath.Join(gopath, "pkg", "mod", "cache")

	targets = append(targets,
		model.TargetItem{
			Key:          "go_build",
			Label:        "Go Build Cache",
			Path:         goBuild,
			Category:     model.CategoryGo,
			WipeContents: false,
			Description:  "Compiled Go packages and link artifacts",
		},
		model.TargetItem{
			Key:          "go_mod",
			Label:        "Go Module Download Cache",
			Path:         goMod,
			Category:     model.CategoryGo,
			WipeContents: false,
			Description:  "Downloaded Go module source zip caches",
		},
	)

	// 5. Android & Gradle
	gradleCache := filepath.Join(home, ".gradle", "caches")
	targets = append(targets, model.TargetItem{
		Key:          "gradle_cache",
		Label:        "Gradle Dependency Caches",
		Path:         gradleCache,
		Category:     model.CategoryAndroid,
		WipeContents: false,
		Description:  "Cached jar/aar files and transform artifacts",
	})

	// 6. Python
	pipCache := filepath.Join(home, ".cache", "pip")
	if runtime.GOOS == "windows" && localApp != "" {
		pipCache = filepath.Join(localApp, "pip", "cache")
	} else if runtime.GOOS == "darwin" {
		pipCache = filepath.Join(home, "Library", "Caches", "pip")
	}
	targets = append(targets, model.TargetItem{
		Key:          "pip_cache",
		Label:        "Python Pip Cache",
		Path:         pipCache,
		Category:     model.CategoryPython,
		WipeContents: false,
		Description:  "Downloaded Python wheel and package cache",
	})

	// 7. Append Extended Stacks (Rust, JVM, .NET, IDEs)
	targets = append(targets, GetExtraTargets()...)

	return targets
}

// ProjectArtifactNames returns list of removable folder names inside project repos.
func ProjectArtifactNames(category model.Category) []string {
	switch category {
	case model.CategoryNextJS:
		return []string{".next", "node_modules", "dist", "out", ".turbo"}
	case model.CategoryFlutter:
		return []string{"build", ".dart_tool"}
	case model.CategoryGo:
		return []string{"bin"}
	case model.CategoryAndroid:
		return []string{"build", ".gradle"}
	case model.CategoryPython:
		return []string{"__pycache__", ".pytest_cache", ".venv"}
	default:
		return ProjectArtifactNamesExtra(category)
	}
}
