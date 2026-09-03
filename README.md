# 🧹 devCleaner

> High-performance, zero-dependency, cross-platform CLI storage optimizer designed specifically for developers.

Cleans gigabytes of stale developer caches, package stores, build artifacts, and system/user temporary files safely.

---

## ✨ Features

- **Zero Dependencies**: Pure Go standard library. No runtimes, Python, or Node needed.
- **Cross-Platform**: Standalone binaries for Windows (`.exe`), Linux, and macOS (Intel & Apple Silicon), plus a POSIX shell script (`devcleaner.sh`).
- **Interactive Wizard Mode**: Numbered item selection allows deleting everything or selecting specific items (e.g. `1, 3, 5`).
- **10+ Supported Developer Stacks**:
  - `temp` (User & System temp files — always scanned)
  - `nextjs` (Next.js, Node, Bun, NPM, PNPM, Yarn)
  - `flutter` (Flutter, Dart, Pub cache)
  - `go` (Go build cache, module cache)
  - `android` (Gradle dependency caches, intermediates)
  - `python` (Pip wheel cache, `__pycache__`)
  - `rust` (Cargo registry cache, `target/`)
  - `jvm` (Maven `.m2/repository`, `target/`)
  - `dotnet` (.NET NuGet packages, `bin/`, `obj/`)
  - `cpp` (CMake build folders, `.cache`)
  - `ide` (VS Code cache, `CachedData`, `CachedExtensionVSIXs`)
- **Workspace Build Artifact Scanner**: Optionally audits your project folders (e.g. `C:\Projects`) for heavy build artifacts.
- **Safety First**:
  - Always shows a detailed summary table before doing anything.
  - Requires explicit confirmation unless `--force` / `-y` is passed.
  - Full `--scan` / `--dry-run` preview support.
  - Graceful handling of locked or active files.

---

## 🚀 Quick Start

### Windows

#### 1. Interactive Mode (Default)
Simply run the executable or use `-i`:
```cmd
devcleaner.exe
# or
devcleaner.exe -i
```
Follow the interactive prompts to pick your stack, preview sizes, and choose whether to delete all or select specific items.

#### 2. Help Manual
```cmd
devcleaner.exe --help
```

#### 3. Scan Only (Dry Run)
Check how much space you can reclaim without deleting anything:
```cmd
devcleaner.exe --scan --all
devcleaner.exe --scan --projects=C:\Projects
```

#### 4. Automatic Fast Cleanup
```cmd
# Clean Next.js, Flutter, and Go caches + Temp:
devcleaner.exe --stack=nextjs,flutter,go --force

# Clean everything including projects workspace:
devcleaner.exe --all --projects=C:\Projects --force
```

---

### Linux & macOS

#### Standalone Binary
```bash
chmod +x devcleaner-linux
./devcleaner-linux -i
```
*(On macOS, use `devcleaner-darwin-arm64` or `devcleaner-darwin-amd64`)*

#### Standalone Shell Script
```bash
chmod +x devcleaner.sh
./devcleaner.sh -i
```

---

## 🛠️ CLI Flags Reference

| Flag | Shorthand | Description |
| :--- | :--- | :--- |
| `--interactive` | `-i` | Launches interactive wizard mode (default if no flags). |
| `--scan`, `--dry-run` | `-s` | Audits and displays reclaimable space without deleting. |
| `--help` | `-h` | Displays detailed usage manual and examples. |
| `--all` | `-a` | Selects all 10 developer stacks automatically. |
| `--stack=<list>` | | Comma-separated stacks: `nextjs,flutter,go,rust,jvm,dotnet,ide`. |
| `--projects=<path>` | `-p` | Scans workspace directory for project build folders. |
| `--force` | `-y` | Confirms deletion automatically (for scheduled scripts/cron). |
