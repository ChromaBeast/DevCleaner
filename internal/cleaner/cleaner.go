package cleaner

import (
	"os"
	"path/filepath"

	"devcleaner/internal/model"
)

// CleanResult tracks the outcome of a cleanup operation.
type CleanResult struct {
	FreedBytes   int64
	DeletedFiles int
	SkippedFiles int
	Errors       []error
}

// CleanItem executes deletion for a single ScanResult target.
func CleanItem(item model.ScanResult) CleanResult {
	res := CleanResult{}
	target := item.Target

	if _, err := os.Stat(target.Path); os.IsNotExist(err) {
		return res
	}

	if target.WipeContents {
		cleanDirectoryContents(target.Path, &res)
	} else {
		err := os.RemoveAll(target.Path)
		if err == nil {
			res.FreedBytes += item.SizeBytes
			res.DeletedFiles += item.FileCount
		} else {
			// If whole folder delete failed (e.g. lock), attempt child wipe
			cleanDirectoryContents(target.Path, &res)
			_ = os.Remove(target.Path)
		}
	}

	return res
}

// cleanDirectoryContents deletes entries inside a folder while keeping the folder intact.
func cleanDirectoryContents(dir string, res *CleanResult) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		res.Errors = append(res.Errors, err)
		return
	}

	for _, entry := range entries {
		p := filepath.Join(dir, entry.Name())
		info, statErr := entry.Info()
		size := int64(0)
		if statErr == nil && !entry.IsDir() {
			size = info.Size()
		}

		if err := os.RemoveAll(p); err == nil {
			res.FreedBytes += size
			res.DeletedFiles++
		} else {
			res.SkippedFiles++
		}
	}
}

// CleanBatch cleans multiple targets sequentially and reports overall results.
func CleanBatch(items []model.ScanResult, onProgress func(model.TargetItem, CleanResult)) CleanResult {
	total := CleanResult{}

	for _, item := range items {
		if item.SizeBytes == 0 {
			continue
		}
		res := CleanItem(item)
		total.FreedBytes += res.FreedBytes
		total.DeletedFiles += res.DeletedFiles
		total.SkippedFiles += res.SkippedFiles
		total.Errors = append(total.Errors, res.Errors...)

		if onProgress != nil {
			onProgress(item.Target, res)
		}
	}

	return total
}
