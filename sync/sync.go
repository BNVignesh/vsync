package sync

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

type Options struct {
	Archive  bool
	Delete   bool
	DryRun   bool
	Verbose  bool
	Preserve []string
}

type FileInfo struct {
	Path      string
	RelPath   string
	Size      int64
	ModTime   time.Time
	Mode      os.FileMode
	IsDir     bool
	IsSymlink bool
}

func Sync(source, dest string, opts Options) error {
	if opts.Archive {
		opts.Preserve = []string{"mode", "ownership", "timestamps"}
	}

	files, err := walkDirectory(source)
	if err != nil {
		return fmt.Errorf("failed to walk source directory: %w", err)
	}

	if err := os.MkdirAll(dest, 0755); err != nil {
		return fmt.Errorf("failed to create destination directory: %w", err)
	}

	destFiles, err := walkDirectory(dest)
	if err != nil {
		if !os.IsNotExist(err) {
			return fmt.Errorf("failed to walk destination directory: %w", err)
		}
		destFiles = make(map[string]FileInfo)
	}

	destFileMap := make(map[string]FileInfo)
	for _, f := range destFiles {
		destFileMap[f.RelPath] = f
	}

	actions := 0

	for _, file := range files {
		destPath := filepath.Join(dest, file.RelPath)

		destInfo, exists := destFileMap[file.RelPath]

		if file.IsDir {
			if err := os.MkdirAll(destPath, 0755); err != nil && !os.IsExist(err) {
				return fmt.Errorf("failed to create directory %s: %w", destPath, err)
			}
			if opts.Verbose && !opts.DryRun {
				fmt.Printf("created directory: %s\n", destPath)
			}
			continue
		}

		if file.IsSymlink {
			if err := copySymlink(source, dest, file); err != nil {
				return err
			}
			continue
		}

		needsCopy := !exists
		if exists && !destInfo.IsDir {
			needsCopy = needsUpdate(file, destInfo)
		}

		if needsCopy {
			actions++
			if opts.DryRun {
				fmt.Printf("[dry-run] would copy: %s -> %s\n", file.Path, destPath)
			} else {
				if err := copyFile(file.Path, destPath, opts); err != nil {
					return fmt.Errorf("failed to copy %s: %w", file.Path, err)
				}
				if opts.Verbose {
					fmt.Printf("copied: %s -> %s\n", file.Path, destPath)
				}
			}
		} else if opts.Verbose && exists {
			fmt.Printf("unchanged: %s\n", file.RelPath)
		}
	}

	if opts.Delete {
		srcRelPaths := make(map[string]bool)
		for _, f := range files {
			srcRelPaths[f.RelPath] = true
		}

		for relPath, destInfo := range destFileMap {
			if !srcRelPaths[relPath] {
				actions++
				destPath := filepath.Join(dest, relPath)
				if opts.DryRun {
					fmt.Printf("[dry-run] would delete: %s\n", destPath)
				} else {
					if err := removePath(destPath, destInfo.IsDir); err != nil {
						return fmt.Errorf("failed to delete %s: %w", destPath, err)
					}
					if opts.Verbose {
						fmt.Printf("deleted: %s\n", destPath)
					}
				}
			}
		}
	}

	fmt.Printf("Sync complete. %d action(s) taken.\n", actions)
	return nil
}

func walkDirectory(dir string) (map[string]FileInfo, error) {
	files := make(map[string]FileInfo)

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}

		if relPath == "." {
			return nil
		}

		isSymlink := false
		if info.Mode()&os.ModeSymlink != 0 {
			isSymlink = true
		}

		files[relPath] = FileInfo{
			Path:      path,
			RelPath:   relPath,
			Size:      info.Size(),
			ModTime:   info.ModTime(),
			Mode:      info.Mode(),
			IsDir:     info.IsDir(),
			IsSymlink: isSymlink,
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return files, nil
}

func needsUpdate(src, dest FileInfo) bool {
	if src.Size != dest.Size {
		return true
	}

	srcTime := src.ModTime.Truncate(time.Second)
	destTime := dest.ModTime.Truncate(time.Second)
	if srcTime.After(destTime) {
		return true
	}

	return false
}

func copyFile(src, dst string, opts Options) error {
	srcFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	dstFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer dstFile.Close()

	if _, err := io.Copy(dstFile, srcFile); err != nil {
		return err
	}

	if err := dstFile.Sync(); err != nil {
		return err
	}

	if err := copyMetadata(src, dst, opts); err != nil {
		return err
	}

	return nil
}

func copyMetadata(src, dst string, opts Options) error {
	srcInfo, err := os.Stat(src)
	if err != nil {
		return err
	}

	shouldPreserve := func(attr string) bool {
		if len(opts.Preserve) == 0 {
			return opts.Archive
		}
		for _, p := range opts.Preserve {
			if p == attr || p == "all" {
				return true
			}
		}
		return false
	}

	if shouldPreserve("mode") || shouldPreserve("permissions") {
		if err := os.Chmod(dst, srcInfo.Mode()); err != nil {
			return err
		}
	}

	if shouldPreserve("timestamps") || shouldPreserve("times") {
		if err := os.Chtimes(dst, srcInfo.ModTime(), srcInfo.ModTime()); err != nil {
			return err
		}
	}

	return nil
}

func copySymlink(source, dest string, file FileInfo) error {
	link, err := os.Readlink(file.Path)
	if err != nil {
		return err
	}

	destPath := filepath.Join(dest, file.RelPath)

	exists, err := exists(destPath)
	if err != nil {
		return err
	}
	if exists {
		if err := os.Remove(destPath); err != nil {
			return err
		}
	}

	if err := os.Symlink(link, destPath); err != nil {
		return err
	}

	return nil
}

func exists(path string) (bool, error) {
	_, err := os.Lstat(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

func removePath(path string, isDir bool) error {
	if isDir {
		return os.RemoveAll(path)
	}
	return os.Remove(path)
}
