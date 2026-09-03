#!/usr/bin/env bash
# devCleaner - Cross-Platform Developer Storage Optimizer for Linux and macOS
set -euo pipefail

SCAN_ONLY=false; FORCE=false; ALL=false; INTERACTIVE=false; STACKS=""; PROJECT_DIR=""

show_help() {
  cat << 'EOF'
devCleaner - Cross-Platform Developer Storage Optimizer
Usage: ./devcleaner.sh [FLAGS]
Flags:
  -i, --interactive      Launch interactive wizard mode
  -s, --scan, --dry-run  Scan and audit storage without deleting
  -a, --all              Select all developer stacks
  -y, --force            Delete without confirmation prompt
      --stack=<list>     Comma-separated stacks (nextjs,flutter,go,rust,jvm,dotnet,ide)
  -p, --projects=<path>  Scan workspace for build artifacts
  -h, --help             Show this help manual
EOF
  exit 0
}

for arg in "$@"; do
  case $arg in
    --scan|--dry-run|-s) SCAN_ONLY=true ;;
    --force|-y) FORCE=true ;;
    --all|-a) ALL=true ;;
    -i|--interactive) INTERACTIVE=true ;;
    -h|--help) show_help ;;
    --stack=*) STACKS="${arg#*=}" ;;
    --projects=*|-p=*) PROJECT_DIR="${arg#*=}" ;;
    *) echo "Unknown option: $arg"; exit 1 ;;
  esac
done

echo "=================================================="
echo "          devCleaner (Linux / macOS)              "
echo "=================================================="
echo "Note: User and System Temp files are always scanned."
echo ""

declare -A SELECTED
SELECTED["temp"]=1

if [ "$ALL" = true ]; then
  for s in nextjs flutter go android python rust jvm dotnet cpp ide; do SELECTED["$s"]=1; done
elif [ -n "$STACKS" ]; then
  IFS=',' read -ra ADDR <<< "$STACKS"
  for s in "${ADDR[@]}"; do SELECTED["$s"]=1; done
else
  echo "Select the technologies you want to scan:"
  echo "  [ 1] Next.js / Node / Bun   [ 6] Rust / Cargo"
  echo "  [ 2] Flutter / Dart         [ 7] Java / Maven"
  echo "  [ 3] Go                     [ 8] .NET / C#"
  echo "  [ 4] Android / Gradle       [ 9] C / C++ / CMake"
  echo "  [ 5] Python                 [10] IDE (VS Code)"
  echo "  [ A] All stacks             [ T] Temp files only"
  read -r -p "Enter choices (e.g. '1,2,3' or 'A') [Default: A]: " CHOICE
  CHOICE="${CHOICE:-A}"
  if [[ "$CHOICE" =~ ^[Aa] ]]; then
    for s in nextjs flutter go android python rust jvm dotnet cpp ide; do SELECTED["$s"]=1; done
  else
    [[ "$CHOICE" =~ 1 ]] && SELECTED["nextjs"]=1
    [[ "$CHOICE" =~ 2 ]] && SELECTED["flutter"]=1
    [[ "$CHOICE" =~ 3 ]] && SELECTED["go"]=1
    [[ "$CHOICE" =~ 4 ]] && SELECTED["android"]=1
    [[ "$CHOICE" =~ 5 ]] && SELECTED["python"]=1
    [[ "$CHOICE" =~ 6 ]] && SELECTED["rust"]=1
    [[ "$CHOICE" =~ 7 ]] && SELECTED["jvm"]=1
    [[ "$CHOICE" =~ 8 ]] && SELECTED["dotnet"]=1
    [[ "$CHOICE" =~ 9 ]] && SELECTED["cpp"]=1
    [[ "$CHOICE" =~ 10 ]] && SELECTED["ide"]=1
  fi
  if [ -z "$PROJECT_DIR" ]; then
    read -r -p "Scan a project directory? (Enter path or press Enter to skip): " PROJECT_DIR
  fi
fi

TARGETS=()
[ -d "${TMPDIR:-/tmp}" ] && TARGETS+=("${TMPDIR:-/tmp}:User Temp:temp:wipe")
[ -d "/var/tmp" ] && TARGETS+=("/var/tmp:System Temp:temp:wipe")
[ -n "${SELECTED[nextjs]:-}" ] && {
  [ -d "$HOME/.bun/install/cache" ] && TARGETS+=("$HOME/.bun/install/cache:Bun Cache:nextjs:rm")
  [ -d "$HOME/.npm" ] && TARGETS+=("$HOME/.npm:NPM Cache:nextjs:rm")
  [ -d "$HOME/.local/share/pnpm/store" ] && TARGETS+=("$HOME/.local/share/pnpm/store:PNPM Store:nextjs:rm")
}
[ -n "${SELECTED[flutter]:-}" ] && [ -d "$HOME/.pub-cache" ] && TARGETS+=("$HOME/.pub-cache:Pub Cache:flutter:rm")
[ -n "${SELECTED[go]:-}" ] && [ -d "$HOME/.cache/go-build" ] && TARGETS+=("$HOME/.cache/go-build:Go Build Cache:go:rm")
[ -n "${SELECTED[android]:-}" ] && [ -d "$HOME/.gradle/caches" ] && TARGETS+=("$HOME/.gradle/caches:Gradle Caches:android:rm")
[ -n "${SELECTED[python]:-}" ] && [ -d "$HOME/.cache/pip" ] && TARGETS+=("$HOME/.cache/pip:Pip Cache:python:rm")
[ -n "${SELECTED[rust]:-}" ] && [ -d "$HOME/.cargo/registry/cache" ] && TARGETS+=("$HOME/.cargo/registry/cache:Cargo Cache:rust:rm")
[ -n "${SELECTED[jvm]:-}" ] && [ -d "$HOME/.m2/repository" ] && TARGETS+=("$HOME/.m2/repository:Maven Repo:jvm:rm")
[ -n "${SELECTED[dotnet]:-}" ] && [ -d "$HOME/.nuget/packages" ] && TARGETS+=("$HOME/.nuget/packages:NuGet Cache:dotnet:rm")

if [ -n "$PROJECT_DIR" ] && [ -d "$PROJECT_DIR" ]; then
  for p in "$PROJECT_DIR"/*; do
    [ -d "$p" ] || continue
    name=$(basename "$p")
    [ -n "${SELECTED[nextjs]:-}" ] && [ -d "$p/node_modules" ] && TARGETS+=("$p/node_modules:$name (node_modules):nextjs:rm")
    [ -n "${SELECTED[nextjs]:-}" ] && [ -d "$p/.next" ] && TARGETS+=("$p/.next:$name (.next):nextjs:rm")
    [ -n "${SELECTED[flutter]:-}" ] && [ -d "$p/build" ] && TARGETS+=("$p/build:$name (build):flutter:rm")
    [ -n "${SELECTED[flutter]:-}" ] && [ -d "$p/.dart_tool" ] && TARGETS+=("$p/.dart_tool:$name (.dart_tool):flutter:rm")
    [ -n "${SELECTED[rust]:-}" ] && [ -d "$p/target" ] && TARGETS+=("$p/target:$name (target):rust:rm")
  done
fi

echo ""; printf "%-4s %-26s %-10s %-10s %s\n" "#" "TARGET" "CATEGORY" "SIZE" "PATH"
echo "-----------------------------------------------------------------------------------"
CLEAN_LIST=(); idx=1
for item in "${TARGETS[@]}"; do
  IFS=":" read -r path label cat mode <<< "$item"
  if [ -d "$path" ]; then
    size=$(du -sh "$path" 2>/dev/null | cut -f1 || echo "0B")
    printf "[%2d] %-26s %-10s %-10s %s\n" "$idx" "${label:0:25}" "$cat" "$size" "$path"
    CLEAN_LIST+=("$item"); idx=$((idx+1))
  fi
done
echo "-----------------------------------------------------------------------------------"

[ ${#CLEAN_LIST[@]} -eq 0 ] && { echo "No target files found."; exit 0; }
[ "$SCAN_ONLY" = true ] && { echo "[Dry-run] Scan complete. No files deleted."; exit 0; }

if [ "$FORCE" != true ]; then
  read -r -p "Proceed with deletion? This cannot be undone. [y/N]: " CONFIRM
  [[ ! "$CONFIRM" =~ ^[Yy] ]] && { echo "Operation cancelled."; exit 0; }
fi

echo -e "\nCleaning targets..."
for item in "${CLEAN_LIST[@]}"; do
  IFS=":" read -r path label cat mode <<< "$item"
  echo "  Cleaning: $label ..."
  [ "$mode" = "wipe" ] && find "$path" -mindepth 1 -delete 2>/dev/null || rm -rf "$path" 2>/dev/null || true
done
echo "Cleanup complete!"
