package nginx

import (
	"gacor/internal/config"
	"os"
	"path/filepath"
	"regexp"
)

func IsInstalled(version string) bool {
	exe := ExePath(version)
	_, err := os.Stat(exe)
	return err == nil
}

func ExePath(version string) string {
	return filepath.Join(config.NginxDir(), "nginx-"+version, "nginx.exe")
}

func ConfPath(version string) string {
	return filepath.Join(config.NginxDir(), "nginx-"+version, "conf", "nginx.conf")
}

// InstalledVersions returns all Nginx versions found in the bin directory.
func InstalledVersions() ([]string, error) {
	entries, err := os.ReadDir(config.NginxDir())
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	re := regexp.MustCompile(`^nginx-(\d+\.\d+\.\d+)$`)
	var out []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		match := re.FindStringSubmatch(entry.Name())
		if len(match) == 2 {
			out = append(out, match[1])
		}
	}
	return out, nil
}

// RemoveVersion removes the installation directory for the specified Nginx version.
func RemoveVersion(version string) error {
	dir := filepath.Join(config.NginxDir(), "nginx-"+version)
	return os.RemoveAll(dir)
}
