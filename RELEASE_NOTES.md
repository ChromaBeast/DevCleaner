### 🧹 devCleaner v1.0.0

High-performance, zero-dependency, cross-platform CLI developer storage optimizer.

#### ✨ Features
- **Zero Dependencies**: Single standalone native binaries for Windows, Linux, and macOS.
- **Interactive Wizard Mode**: Step-by-step tech stack selection and numbered item cleanup.
- **Always Scans Temp**: Cleans User Temp and System Temp directories.
- **10+ Developer Tech Stacks**:
  - Next.js / Node.js / Bun (`.next`, `node_modules`, caches)
  - Flutter / Dart (`.pub-cache`, `build/`, `.dart_tool/`)
  - Go (`go-build` cache, mod cache, `bin/`)
  - Android / Gradle (`.gradle/caches`, intermediates)
  - Python (`pip` cache, `__pycache__`, `.pytest_cache`)
  - Rust / Cargo (`cargo` registry cache, `target/`)
  - Java / Maven (`.m2/repository`, `target/`)
  - .NET / C# (NuGet cache, `bin/`, `obj/`)
  - C / C++ / CMake (`cmake-build-*`, `.cache/`)
  - IDE Caches (VS Code cache, `CachedData`)
- **Safety First**: Detailed itemized preview before any deletion, `--scan` / `--dry-run` support, and graceful locked file handling.

#### 📦 Download Assets
- **Windows x64**: `devcleaner.exe`
- **Linux x64**: `devcleaner-linux`
- **macOS Apple Silicon (M1/M2/M3/M4)**: `devcleaner-darwin-arm64`
- **macOS Intel**: `devcleaner-darwin-amd64`
- **Linux / macOS Shell Script**: `devcleaner.sh`
