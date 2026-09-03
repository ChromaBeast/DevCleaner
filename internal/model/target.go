package model

import "fmt"

// Category represents a tech stack or cleanable category.
type Category string

const (
	CategoryTemp    Category = "temp"
	CategoryNextJS  Category = "nextjs"
	CategoryFlutter Category = "flutter"
	CategoryGo      Category = "go"
	CategoryAndroid Category = "android"
	CategoryPython  Category = "python"
	CategoryRust    Category = "rust"
	CategoryJVM     Category = "jvm"
	CategoryDotNet  Category = "dotnet"
	CategoryCPP     Category = "cpp"
	CategoryIDE     Category = "ide"
)

// TargetItem represents a specific folder, cache, or artifact rule.
type TargetItem struct {
	Key          string
	Label        string
	Path         string
	Category     Category
	WipeContents bool // If true, empty directory contents instead of deleting parent folder
	IsProject    bool // True if discovered inside project directories
	Description  string
}

// ScanResult holds the calculated metrics for a TargetItem.
type ScanResult struct {
	Target    TargetItem
	SizeBytes int64
	FileCount int
	Err       error
}

// FormatSize converts a byte count into a readable human format.
func FormatSize(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.2f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}
