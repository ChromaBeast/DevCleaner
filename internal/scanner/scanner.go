package scanner

import (
	"os"
	"path/filepath"
	"sync"

	"devcleaner/internal/config"
	"devcleaner/internal/model"
)

// MeasureDirectory computes total size in bytes and file count for a directory.
func MeasureDirectory(path string) (int64, int, error) {
	var totalSize int64
	var fileCount int

	info, err := os.Stat(path)
	if err != nil {
		return 0, 0, err
	}
	if !info.IsDir() {
		return info.Size(), 1, nil
	}

	err = filepath.WalkDir(path, func(p string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		if d != nil && !d.IsDir() {
			if fi, err := d.Info(); err == nil {
				totalSize += fi.Size()
				fileCount++
			}
		}
		return nil
	})

	return totalSize, fileCount, err
}

// ScanTargets scans the provided targets concurrently and returns their metrics.
func ScanTargets(targets []model.TargetItem) []model.ScanResult {
	results := make([]model.ScanResult, len(targets))
	var wg sync.WaitGroup

	// Worker semaphore to prevent disk I/O thrashing
	sem := make(chan struct{}, 16)

	for i, t := range targets {
		wg.Add(1)
		go func(idx int, target model.TargetItem) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			if _, err := os.Stat(target.Path); os.IsNotExist(err) {
				results[idx] = model.ScanResult{Target: target, SizeBytes: 0, FileCount: 0}
				return
			}
			size, count, err := MeasureDirectory(target.Path)
			results[idx] = model.ScanResult{
				Target:    target,
				SizeBytes: size,
				FileCount: count,
				Err:       err,
			}
		}(i, t)
	}

	wg.Wait()
	return results
}

// ScanProjectDir inspects a workspace directory (e.g. C:\Projects) for cleanable build artifacts.
func ScanProjectDir(root string, categories map[model.Category]bool) []model.TargetItem {
	var found []model.TargetItem
	seen := make(map[string]bool)

	entries, err := os.ReadDir(root)
	if err != nil {
		return found
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		projPath := filepath.Join(root, entry.Name())

		for cat := range categories {
			for _, artifact := range config.ProjectArtifactNames(cat) {
				artPath := filepath.Join(projPath, artifact)
				if seen[artPath] {
					continue
				}
				if fi, err := os.Stat(artPath); err == nil && fi.IsDir() {
					seen[artPath] = true
					found = append(found, model.TargetItem{
						Key:          entry.Name() + "_" + artifact,
						Label:        entry.Name() + " (" + artifact + ")",
						Path:         artPath,
						Category:     cat,
						WipeContents: false,
						IsProject:    true,
						Description:  "Build artifact in " + entry.Name(),
					})
				}
			}

			// Check nested Android build in Flutter/Android projects
			if cat == model.CategoryFlutter || cat == model.CategoryAndroid {
				androidGradle := filepath.Join(projPath, "android", ".gradle")
				if !seen[androidGradle] {
					if fi, err := os.Stat(androidGradle); err == nil && fi.IsDir() {
						seen[androidGradle] = true
						found = append(found, model.TargetItem{
							Key:          entry.Name() + "_android_gradle",
							Label:        entry.Name() + " (android/.gradle)",
							Path:         androidGradle,
							Category:     cat,
							WipeContents: false,
							IsProject:    true,
							Description:  "Android build cache in " + entry.Name(),
						})
					}
				}
			}
		}
	}

	return found
}
