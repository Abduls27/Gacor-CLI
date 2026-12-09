package php

import (
	"gacor/internal/config"
	"os"
	"os/exec"
	"path/filepath"
)

func ActiveDir() string {
	return filepath.Join(config.PHPDir(), "current")
}

// SetActive points the stable "current" junction at the given PHP version.
func SetActive(version string) error {
	active := ActiveDir()
	target := filepath.Join(config.PHPDir(), "php-"+version)

	if _, err := os.Lstat(active); err == nil {
		if err := os.Remove(active); err != nil {
			return err
		}
	}

	cmd := exec.Command("cmd", "/c", "mklink", "/J", active, target)
	cmd.Stdout = nil
	cmd.Stderr = nil
	return cmd.Run()
}