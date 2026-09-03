package ui

import "fmt"

// PrintHelp displays the formatted manual and command-line usage.
func PrintHelp() {
	fmt.Println(`================================================================================
               devCleaner - Developer Storage Optimizer CLI
================================================================================
A cross-platform tool to scan and safely clean developer caches, package stores,
project build artifacts, and system/user temporary files.

USAGE:
  devcleaner [FLAGS]

FLAGS:
  -i, --interactive      Launch full interactive wizard mode (default if no flags)
  -s, --scan, --dry-run  Scan and audit storage without deleting any files
  -a, --all              Automatically select all supported developer stacks
  -y, --force            Proceed with deletion without confirmation prompts
      --stack=<list>     Comma-separated stacks (e.g. nextjs,flutter,go,rust,jvm,dotnet)
  -p, --projects=<path>  Scan workspace path for build artifacts (e.g. C:\Projects)
  -h, --help             Display this help manual and exit

INTERACTIVE MODE:
  Running 'devcleaner' without arguments or with '-i' runs an interactive menu:
  1. Pick your technologies (Next.js, Flutter, Go, Android, Python, Rust, etc.).
  2. Optionally scan your projects directory for heavy build artifacts.
  3. Review an itemized size table with numbered entries [ 1], [ 2]...
  4. Choose [A] Delete All, [S] Select specific items (e.g. "1, 2, 4"), or [C] Cancel.

SUPPORTED STACKS:
  • temp      User Temp, Windows Temp / Linux /var/tmp (always audited)
  • nextjs    Bun cache, npm cache, pnpm store, yarn cache, .next, node_modules
  • flutter   Pub cache (~/.pub-cache), build/, .dart_tool/, android/.gradle
  • go        Go build cache, Go module download cache, bin/
  • android   Gradle caches (~/.gradle/caches), Android SDK intermediates
  • python    Pip wheel cache, __pycache__, .pytest_cache
  • rust      Cargo registry cache (~/.cargo/registry/cache), target/
  • jvm       Maven local repository (~/.m2/repository), target/
  • dotnet    NuGet package cache (~/.nuget/packages), bin/, obj/
  • cpp       C/C++ build folders (cmake-build-*, .cache)
  • ide       VS Code cache, CachedData, CachedExtensionVSIXs

EXAMPLES:
  devcleaner                       # Launch interactive wizard
  devcleaner -i                    # Launch interactive wizard explicitly
  devcleaner --scan                # Dry-run audit across all caches
  devcleaner --scan --projects=C:\Projects
  devcleaner --stack=nextjs,flutter,go -y
  devcleaner --all --projects=C:\Projects -y
================================================================================`)
}
