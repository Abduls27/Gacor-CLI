package cache

import (
	"archive/zip"
	"context"
	"fmt"
	"gacor/internal/config"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const (
	serverExe     = "redis-server.exe"
	installedMark = ".gacor-installed"
)

// InstallDir adalah folder install satu versi, misal bin/cache/redis/7.4.2.
func InstallDir(version string) string {
	return filepath.Join(config.CacheDir(), "redis", version)
}

// ServerPath adalah lokasi redis-server.exe untuk versi tertentu.
func ServerPath(version string) string {
	found, err := findServer(InstallDir(version))
	if err != nil {
		return filepath.Join(InstallDir(version), serverExe)
	}
	return found
}

func IsInstalled(version string) bool {
	_, err := os.Stat(filepath.Join(InstallDir(version), installedMark))
	return err == nil
}

// RemoveVersion removes the Redis installation directory for the given version.
func RemoveVersion(version string) error {
	dir := InstallDir(version)
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	if err := os.Remove(dir + ".zip"); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// RemoveAll removes all installed Redis versions and cached archives.
func RemoveAll() error {
	return os.RemoveAll(filepath.Join(config.CacheDir(), "redis"))
}

// Install mendownload dan mengekstrak release. Kalau sudah terpasang, langsung return.
func Install(ctx context.Context, rel Release, onProgress func(stage, label string, done, total int64)) error {
	if IsInstalled(rel.Version) {
		return nil
	}
	if onProgress == nil {
		onProgress = func(string, string, int64, int64) {}
	}

	dir := InstallDir(rel.Version)
	if err := os.MkdirAll(filepath.Dir(dir), 0755); err != nil {
		return err
	}

	archivePath := dir + ".zip"
	defer os.Remove(archivePath)
	label := "Redis " + rel.Version
	if err := download(ctx, archivePath, rel.URL, label, onProgress); err != nil {
		return err
	}

	onProgress("extract", label, 0, 0)
	if err := extractZip(ctx, archivePath, dir); err != nil {
		return fmt.Errorf("failed to extract %s: %w", label, err)
	}

	server, err := findServer(dir)
	if err != nil {
		return err
	}
	info, err := os.Stat(server)
	if err != nil {
		return err
	}
	if info.Size() == 0 {
		return fmt.Errorf("%s is empty after extraction; check antivirus exclusions and reinstall", serverExe)
	}

	return os.WriteFile(filepath.Join(dir, installedMark), []byte(rel.Version), 0644)
}

func download(ctx context.Context, dest, source, label string, onProgress func(string, string, int64, int64)) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, source, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "gacor cache manager")
	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to download %s: %w", label, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("failed to download %s: server returned HTTP %d", label, resp.StatusCode)
	}

	file, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer file.Close()

	reader := &progressReader{r: resp.Body, label: label, total: resp.ContentLength, onProgress: onProgress}
	_, err = io.Copy(file, reader)
	return err
}

type progressReader struct {
	r          io.Reader
	label      string
	done       int64
	total      int64
	onProgress func(string, string, int64, int64)
}

func (p *progressReader) Read(b []byte) (int, error) {
	n, err := p.r.Read(b)
	p.done += int64(n)
	if n > 0 {
		p.onProgress("download", p.label, p.done, p.total)
	}
	return n, err
}

func extractZip(ctx context.Context, source, destination string) error {
	archive, err := zip.OpenReader(source)
	if err != nil {
		return err
	}
	defer archive.Close()

	root, err := filepath.Abs(destination)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(root, 0755); err != nil {
		return err
	}

	for _, entry := range archive.File {
		if err := ctx.Err(); err != nil {
			return err
		}
		target := filepath.Join(root, filepath.FromSlash(entry.Name))
		rel, err := filepath.Rel(root, target)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return fmt.Errorf("archive contains a path outside the installation directory: %q", entry.Name)
		}
		if entry.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}
		if err := writeEntry(entry, target); err != nil {
			return err
		}
	}
	return nil
}

func writeEntry(entry *zip.File, target string) error {
	in, err := entry.Open()
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

func findServer(root string) (string, error) {
	var found string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.EqualFold(d.Name(), serverExe) {
			found = path
			return filepath.SkipAll
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	if found == "" {
		return "", fmt.Errorf("archive %s does not contain %s", root, serverExe)
	}
	return found, nil
}
