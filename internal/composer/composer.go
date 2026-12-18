package composer

import (
	"encoding/json"
	"errors"
	"fmt"
	"gacor/internal/config"
	"gacor/internal/download"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const (
	versionsURL     = "https://getcomposer.org/versions"
	downloadBaseURL = "https://getcomposer.org"
)

var (
	httpClient = &http.Client{Timeout: 30 * time.Second}
	versionRe  = regexp.MustCompile(`(?i)Composer version\s+([0-9]+(?:\.[0-9]+)+[^\s]*)`)
)

// ProgressFunc receives Composer download/configuration progress events.
type ProgressFunc func(stage, label string, done, total int64)

// VersionInfo describes an available Composer release from getcomposer.org.
type VersionInfo struct {
	Version string `json:"version"`
	Path    string `json:"path"`
}

// Dir returns the directory where GACOR-managed Composer files are stored.
func Dir() string {
	return filepath.Join(config.BinDir(), "composer")
}

// PHARPath returns the path to the GACOR-managed composer.phar.
func PHARPath() string {
	return filepath.Join(Dir(), "composer.phar")
}

// BatPath returns the path to the composer.bat wrapper.
func BatPath() string {
	return filepath.Join(Dir(), "composer.bat")
}

func activePHPExe() string {
	return filepath.Join(config.PHPDir(), "current", "php.exe")
}

func batContent() string {
	return "@echo off\r\n\"%~dp0..\\php\\current\\php.exe\" \"%~dp0composer.phar\" %*\r\n"
}

func isInsideDir(path, dir string) bool {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return false
	}
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(absDir, absPath)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}

// hasGlobalComposer reports whether a composer command is available outside
// GACOR's own composer directory.
func hasGlobalComposer() bool {
	found, err := exec.LookPath("composer")
	if err != nil {
		return false
	}
	return !isInsideDir(found, Dir())
}

// IsManaged reports whether GACOR's own composer.phar is present.
func IsManaged() bool {
	_, err := os.Stat(PHARPath())
	return err == nil
}

// HasGlobal reports whether a Composer command is available outside GACOR.
func HasGlobal() bool {
	return hasGlobalComposer()
}

// IsAvailable reports whether Composer can be used without installing it.
func IsAvailable() bool {
	return IsManaged() || HasGlobal()
}

func writeBat() error {
	if err := os.MkdirAll(Dir(), 0755); err != nil {
		return err
	}
	return os.WriteFile(BatPath(), []byte(batContent()), 0644)
}

func parseLatestVersion(r io.Reader) (VersionInfo, error) {
	var payload struct {
		Stable []VersionInfo `json:"stable"`
	}
	if err := json.NewDecoder(r).Decode(&payload); err != nil {
		return VersionInfo{}, fmt.Errorf("invalid Composer version response: %w", err)
	}
	if len(payload.Stable) == 0 || payload.Stable[0].Version == "" || payload.Stable[0].Path == "" {
		return VersionInfo{}, errors.New("no stable Composer version found")
	}
	return payload.Stable[0], nil
}

// FetchLatestVersion returns the latest stable Composer release.
func FetchLatestVersion() (VersionInfo, error) {
	resp, err := httpClient.Get(versionsURL)
	if err != nil {
		return VersionInfo{}, fmt.Errorf("failed to fetch Composer versions: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return VersionInfo{}, fmt.Errorf("failed to fetch Composer versions: HTTP %d", resp.StatusCode)
	}
	return parseLatestVersion(resp.Body)
}

func officialDownloadURL(info VersionInfo) string {
	if strings.HasPrefix(info.Path, "http://") || strings.HasPrefix(info.Path, "https://") {
		return info.Path
	}
	if !strings.HasPrefix(info.Path, "/") {
		return downloadBaseURL + "/" + info.Path
	}
	return downloadBaseURL + info.Path
}

// downloadURLs returns the GitHub release asset first (faster in practice),
// with the getcomposer.org URL as a fallback.
func downloadURLs(info VersionInfo) []string {
	githubURL := fmt.Sprintf("https://github.com/composer/composer/releases/download/%s/composer.phar", info.Version)
	fallback := officialDownloadURL(info)
	if fallback == "" || fallback == githubURL {
		return []string{githubURL}
	}
	return []string{githubURL, fallback}
}

// InstalledVersion reads the version of GACOR's composer.phar by running it
// with the active PHP runtime.
func InstalledVersion() (string, error) {
	if !IsManaged() {
		return "", errors.New("Composer is not installed")
	}
	phpExe := activePHPExe()
	if _, err := os.Stat(phpExe); err != nil {
		return "", fmt.Errorf("PHP is not active at %s; run: gacor php use", phpExe)
	}
	cmd := exec.Command(phpExe, PHARPath(), "--version", "--no-ansi")
	output, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(output))
		if msg != "" {
			return "", fmt.Errorf("failed to read Composer version: %w: %s", err, msg)
		}
		return "", fmt.Errorf("failed to read Composer version: %w", err)
	}
	matches := versionRe.FindStringSubmatch(string(output))
	if len(matches) < 2 {
		return "", fmt.Errorf("failed to parse Composer version from output: %s", strings.TrimSpace(string(output)))
	}
	return matches[1], nil
}

func versionSegments(v string) []int {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(v, "v")
	if idx := strings.Index(v, "-"); idx >= 0 {
		v = v[:idx]
	}
	parts := strings.Split(v, ".")
	out := make([]int, 0, len(parts))
	for _, part := range parts {
		n := 0
		for _, r := range part {
			if r < '0' || r > '9' {
				break
			}
			n = n*10 + int(r-'0')
		}
		out = append(out, n)
	}
	return out
}

func compareVersions(a, b string) int {
	pa := versionSegments(a)
	pb := versionSegments(b)
	n := len(pa)
	if len(pb) > n {
		n = len(pb)
	}
	for i := 0; i < n; i++ {
		var x, y int
		if i < len(pa) {
			x = pa[i]
		}
		if i < len(pb) {
			y = pb[i]
		}
		if x < y {
			return -1
		}
		if x > y {
			return 1
		}
	}
	return 0
}

// IsNewer reports whether latest is a newer version than current.
func IsNewer(latest, current string) bool {
	return compareVersions(latest, current) > 0
}

// InstallVersion downloads the given Composer release and installs it as
// GACOR's composer.phar, verifying it with the active PHP runtime.
func InstallVersion(info VersionInfo, onEvent ProgressFunc) error {
	if info.Version == "" || info.Path == "" {
		return errors.New("invalid Composer version information")
	}
	phpExe := activePHPExe()
	if _, err := os.Stat(phpExe); err != nil {
		return fmt.Errorf("PHP is not active at %s; run: gacor php use", phpExe)
	}
	if err := os.MkdirAll(Dir(), 0755); err != nil {
		return err
	}

	tmpPath := filepath.Join(Dir(), "composer.download.phar")
	defer os.Remove(tmpPath)

	label := "Composer " + info.Version
	var lastErr error
	downloaded := false
	for _, source := range downloadURLs(info) {
		err := download.FileWithProgress(tmpPath, source, label, func(label string, done, total int64) {
			if onEvent != nil {
				onEvent("download", label, done, total)
			}
		})
		if err == nil {
			downloaded = true
			break
		}
		lastErr = err
		os.Remove(tmpPath)
	}
	if !downloaded {
		return fmt.Errorf("failed to download Composer: %w", lastErr)
	}

	if onEvent != nil {
		onEvent("configure", label, 0, 0)
	}
	output, err := exec.Command(phpExe, tmpPath, "--version", "--no-ansi").CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(output))
		if msg != "" {
			return fmt.Errorf("failed to verify downloaded Composer: %w: %s", err, msg)
		}
		return fmt.Errorf("failed to verify downloaded Composer: %w", err)
	}
	if !versionRe.Match(output) {
		return fmt.Errorf("downloaded file is not a valid Composer phar: %s", strings.TrimSpace(string(output)))
	}

	if err := os.Rename(tmpPath, PHARPath()); err != nil {
		if removeErr := os.Remove(PHARPath()); removeErr == nil || os.IsNotExist(removeErr) {
			if err := os.Rename(tmpPath, PHARPath()); err != nil {
				return fmt.Errorf("failed to replace composer.phar: %w", err)
			}
		} else {
			return fmt.Errorf("failed to replace composer.phar: %w", err)
		}
	}
	if err := writeBat(); err != nil {
		return fmt.Errorf("failed to create composer.bat: %w", err)
	}
	return nil
}

// Ensure installs Composer for the active PHP runtime without progress
// reporting. See EnsureWithProgress.
func Ensure() (bool, error) {
	return EnsureWithProgress(nil)
}

// EnsureWithProgress installs Composer for the active PHP runtime when
// needed. It returns true when Composer was freshly installed, and false when
// it was skipped because Composer is already available (globally or via
// GACOR).
func EnsureWithProgress(onEvent ProgressFunc) (bool, error) {
	if IsManaged() {
		if _, batErr := os.Stat(BatPath()); os.IsNotExist(batErr) {
			if err := writeBat(); err != nil {
				return false, fmt.Errorf("failed to repair composer.bat: %w", err)
			}
		}
		return false, nil
	}
	if HasGlobal() {
		return false, nil
	}

	phpExe := activePHPExe()
	if _, err := os.Stat(phpExe); err != nil {
		return false, fmt.Errorf("PHP is not active at %s; run: gacor php use", phpExe)
	}

	latest, err := FetchLatestVersion()
	if err != nil {
		return false, err
	}
	if err := InstallVersion(latest, onEvent); err != nil {
		return false, err
	}
	return true, nil
}
