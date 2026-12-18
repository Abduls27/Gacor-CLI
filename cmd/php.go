package cmd

import (
	"errors"
	"fmt"
	"gacor/internal/config"
	"gacor/internal/php"
	"gacor/internal/process"
	"gacor/internal/ui"
	"path/filepath"
	"regexp"
	"sort"

	"github.com/spf13/cobra"
)

var phpCmd = &cobra.Command{
	Use:   "php",
	Short: "Manage PHP versions",
}

func startPHPService(cfg *config.Config) error {
	if running, _ := process.IsRunning("php"); running {
		if err := process.Stop("php"); err != nil {
			return fmt.Errorf("failed to stop the running PHP process: %w", err)
		}
	}

	phpExe := php.CGIPath(cfg.PHPVersion)
	phpDir := filepath.Dir(phpExe)
	workers := cfg.PHPWorkers
	if workers == 0 {
		workers = 4
	}
	phpEnv := []string{
		fmt.Sprintf("PHP_FCGI_CHILDREN=%d", workers),
		"PHP_FCGI_MAX_REQUESTS=1000",
	}
	if err := process.StartBackground("php", phpExe, []string{"-b", "127.0.0.1:9000"}, phpDir, phpEnv); err != nil {
		return fmt.Errorf("failed to start PHP %s: %w", cfg.PHPVersion, err)
	}
	return nil
}

var phpUseCmd = &cobra.Command{
	Use:   "use",
	Short: "Select a PHP version using the arrow keys",
	RunE: func(cmd *cobra.Command, args []string) error {
		ui.Info("Fetching PHP versions from windows.php.net...")
		versions, err := php.FetchAvailableVersions()
		if err != nil {
			ui.Error(err.Error())
			return nil
		}

		cfg, err := config.Load()
		if err != nil {
			return err
		}

		// Mark installed versions in the selector labels.
		items := php.SortedVersions(versions)
		labels := make([]string, len(items))
		for i, v := range items {
			labels[i] = v
			if php.IsInstalled(v) {
				labels[i] += " (installed)"
			}
			if cfg.PHPVersion == v {
				labels[i] += " ◀ active"
			}
		}

		idx, err := ui.SelectIndexed("Select a PHP version:", labels)
		if err != nil {
			return err
		}
		if idx < 0 {
			ui.Warn("Cancelled")
			return nil
		}
		chosen := items[idx]

		if !php.IsInstalled(chosen) {
			err := ui.RunWithProgress(func(onEvent func(ui.ProgressEvent)) error {
				return php.DownloadFromURL(chosen, versions[chosen], cfg, func(stage, label string, done, total int64) {
					onEvent(ui.ProgressEvent{Stage: stage, Label: label, Done: done, Total: total})
				})
			})
			if err != nil {
				return err
			}
		} else {
			ui.Info(fmt.Sprintf("PHP %s is already installed; skipping download", chosen))
		}

		re := regexp.MustCompile(`php-(\d+\.\d+\.\d+)`)
		if matches := re.FindStringSubmatch(versions[chosen]); len(matches) >= 2 {
			cfg.PHPFullVersion = matches[1]
		}
		cfg.PHPVersion = chosen
		if err := php.SetActive(chosen); err != nil {
			return fmt.Errorf("failed to activate PHP %s: %w", chosen, err)
		}
		if err := cfg.Save(); err != nil {
			return err
		}

		ensureComposerAfterPHP()

		if running, _ := process.IsRunning("php"); running {
			ui.Info("Restarting PHP with the selected version...")
			if err := startPHPService(cfg); err != nil {
				return err
			}
			ui.Success(fmt.Sprintf("PHP %s restarted on port 9000", chosen))
		}

		ui.Success(fmt.Sprintf("PHP %s set as the active version", chosen))
		return nil
	},
}

var phpUsePrereleaseCmd = &cobra.Command{
	Use:   "use-pre",
	Short: "Select a pre-release PHP version (RC/dev) — experimental",
	RunE: func(cmd *cobra.Command, args []string) error {
		ui.Warn("Pre-release build — unstable; use at your own risk.")
		ui.Info("Fetching pre-release versions from windows.php.net/downloads/qa...")
		versions, err := php.FetchPrereleaseVersions()
		if err != nil {
			ui.Error(err.Error())
			return nil
		}
		if len(versions) == 0 {
			ui.Warn("No pre-release versions found")
			return nil
		}

		cfg, err := config.Load()
		if err != nil {
			return err
		}

		items := php.SortedVersions(versions)
		labels := make([]string, len(items))
		for i, v := range items {
			labels[i] = v
			if php.IsInstalled(v) {
				labels[i] += " (installed)"
			}
			if cfg.PHPVersion == v {
				labels[i] += " ◀ active"
			}
		}

		idx, err := ui.SelectIndexed("Select a pre-release PHP version:", labels)
		if err != nil {
			return err
		}
		if idx < 0 {
			ui.Warn("Cancelled")
			return nil
		}
		chosen := items[idx]

		if !php.IsInstalled(chosen) {
			err := ui.RunWithProgress(func(onEvent func(ui.ProgressEvent)) error {
				return php.DownloadFromURL(chosen, versions[chosen], cfg, func(stage, label string, done, total int64) {
					onEvent(ui.ProgressEvent{Stage: stage, Label: label, Done: done, Total: total})
				})
			})
			if err != nil {
				return err
			}
		} else {
			ui.Info(fmt.Sprintf("PHP %s is already installed; skipping download", chosen))
		}

		cfg.PHPVersion = chosen
		cfg.PHPFullVersion = chosen
		if err := php.SetActive(chosen); err != nil {
			return fmt.Errorf("failed to activate PHP %s: %w", chosen, err)
		}

		ensureComposerAfterPHP()

		if running, _ := process.IsRunning("php"); running {
			ui.Info("Restarting PHP with the selected version...")
			if err := startPHPService(cfg); err != nil {
				return err
			}
			ui.Success(fmt.Sprintf("PHP %s restarted on port 9000", chosen))
		}

		ui.Success(fmt.Sprintf("PHP %s (pre-release) set as the active version", chosen))
		return nil
	},
}

var phpInstallCmd = &cobra.Command{
	Use:   "install [version]",
	Short: "Install a specific PHP version",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ui.Info("Fetching download URLs from windows.php.net...")
		versions, err := php.FetchAvailableVersions()
		if err != nil {
			return err
		}
		version := ""
		if len(args) == 1 {
			version = args[0]
		} else {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			items := php.SortedVersions(versions)
			labels := make([]string, len(items))
			for i, v := range items {
				labels[i] = v
				if php.IsInstalled(v) {
					labels[i] += " (installed)"
				}
				if cfg.PHPVersion == v {
					labels[i] += " ◀ active"
				}
			}
			idx, err := ui.SelectIndexed("Select a PHP version:", labels)
			if err != nil {
				return err
			}
			if idx < 0 {
				ui.Warn("Cancelled")
				return nil
			}
			version = items[idx]
		}
		if php.IsInstalled(version) {
			ui.Info(fmt.Sprintf("PHP %s is already installed", version))
			return nil
		}
		url, ok := versions[version]
		if !ok {
			return fmt.Errorf("PHP version %s was not found", version)
		}

		cfg, err := config.Load()
		if err != nil {
			return err
		}

		if err := ui.RunWithProgress(func(onEvent func(ui.ProgressEvent)) error {
			return php.DownloadFromURL(version, url, cfg, func(stage, label string, done, total int64) {
				onEvent(ui.ProgressEvent{Stage: stage, Label: label, Done: done, Total: total})
			})
		}); err != nil {
			return err
		}

		if cfg.PHPVersion == "" {
			re := regexp.MustCompile(`php-(\d+\.\d+\.\d+)`)
			if matches := re.FindStringSubmatch(versions[version]); len(matches) >= 2 {
				cfg.PHPFullVersion = matches[1]
			}
			cfg.PHPVersion = version
			if err := php.SetActive(version); err != nil {
				return fmt.Errorf("failed to activate PHP %s: %w", version, err)
			}
			if err := cfg.Save(); err != nil {
				return err
			}
			ensureComposerAfterPHP()
			ui.Success(fmt.Sprintf("PHP %s installed and activated", version))
			return nil
		}

		ui.Success(fmt.Sprintf("PHP %s installed", version))
		ui.Info("Run: gacor php use to activate it")
		return nil
	},
}

var phpCheckCmd = &cobra.Command{
	Use:   "check",
	Short: "Check for and install the latest PHP version",
	RunE: func(cmd *cobra.Command, args []string) error {
		installed, err := php.InstalledVersions()
		if err != nil {
			return err
		}
		if len(installed) == 0 {
			ui.Warn("No PHP versions are installed")
			return nil
		}

		ui.Info("Checking for updates...")
		versions, err := php.FetchAvailableVersions()
		if err != nil {
			ui.Error(err.Error())
			return nil
		}

		type candidate struct{ current, latest string }
		var updates []candidate

		for _, cur := range installed {
			mm := php.MajorMinor(cur)
			latest, ok := php.LatestFor(versions, mm)
			if !ok {
				continue
			}
			if latest == cur {
				ui.Success(fmt.Sprintf("PHP %s is already up to date", cur))
			} else {
				updates = append(updates, candidate{cur, latest})
			}
		}

		if len(updates) == 0 {
			return nil
		}

		// Select the version to update.
		var target candidate
		if len(updates) == 1 {
			u := updates[0]
			label := fmt.Sprintf("Update PHP from %s to %s?", u.current, u.latest)
			idx, err := ui.SelectIndexedWithSearch(label, []string{"Yes, update", "Cancel"}, false)
			if err != nil {
				return err
			}
			if idx != 0 {
				ui.Warn("Cancelled")
				return nil
			}
			target = u
		} else {
			labels := make([]string, 0, len(updates)+1)
			for _, u := range updates {
				labels = append(labels, fmt.Sprintf("%s → %s", php.MajorMinor(u.current), u.latest))
			}
			labels = append(labels, "Cancel")
			idx, err := ui.SelectIndexedWithSearch("Several updates are available; select which one to install:", labels, false)
			if err != nil {
				return err
			}
			if idx < 0 || idx == len(updates) {
				ui.Warn("Cancelled")
				return nil
			}
			target = updates[idx]
		}

		cfg, err := config.Load()
		if err != nil {
			return err
		}

		if cfg.PHPVersion == target.current {
			if running, _ := process.IsRunning("php"); running {
				ui.Warn("PHP is running. Run 'gacor stop' before updating.")
				return nil
			}
		}

		err = ui.RunWithProgress(func(onEvent func(ui.ProgressEvent)) error {
			return php.DownloadFromURL(target.latest, versions[target.latest], cfg, func(stage, label string, done, total int64) {
				onEvent(ui.ProgressEvent{Stage: stage, Label: label, Done: done, Total: total})
			})
		})
		if err != nil {
			return err
		}

		wasActive := cfg.PHPVersion == target.current
		if wasActive {
			cfg.PHPVersion = target.latest
			cfg.PHPFullVersion = target.latest
			if err := php.SetActive(target.latest); err != nil {
				return fmt.Errorf("failed to activate PHP %s: %w", target.latest, err)
			}
			if err := cfg.Save(); err != nil {
				return err
			}
			ensureComposerAfterPHP()
		}

		if err := php.RemoveVersion(target.current); err != nil {
			ui.Warn(fmt.Sprintf("Failed to remove old version %s: %s", target.current, err))
		} else {
			ui.Info(fmt.Sprintf("PHP %s removed", target.current))
		}

		ui.Success(fmt.Sprintf("PHP %s installed%s", target.latest, map[bool]string{true: " and activated", false: ""}[wasActive]))
		return nil
	},
}

var phpRemoveCmd = &cobra.Command{
	Use:   "remove",
	Short: "Remove an installed PHP version",
	RunE: func(cmd *cobra.Command, args []string) error {
		installed, err := php.InstalledVersions()
		if err != nil {
			return err
		}
		if len(installed) == 0 {
			ui.Warn("No PHP versions are installed")
			return nil
		}
		sort.Sort(sort.Reverse(sort.StringSlice(installed)))

		cfg, err := config.Load()
		if err != nil {
			return err
		}
		labels := make([]string, len(installed))
		for i, version := range installed {
			labels[i] = version
			if cfg.PHPVersion == version || cfg.PHPFullVersion == version {
				labels[i] += " ◀ active"
			}
		}

		idx, err := ui.SelectIndexed("Select a PHP version to remove:", labels)
		if err != nil {
			return err
		}
		if idx < 0 {
			ui.Warn("Cancelled")
			return nil
		}
		version := installed[idx]
		active := cfg.PHPVersion == version || cfg.PHPFullVersion == version

		confirmed, err := ui.Confirm(fmt.Sprintf("Remove PHP %s? This will delete its installation files.", version))
		if err != nil {
			if errors.Is(err, ui.ErrPromptCancelled) {
				ui.Warn("Cancelled")
				return nil
			}
			return err
		}
		if !confirmed {
			ui.Warn("Cancelled")
			return nil
		}

		if active {
			if running, _ := process.IsRunning("php"); running {
				if err := process.Stop("php"); err != nil {
					return fmt.Errorf("failed to stop PHP before removing it: %w", err)
				}
			}
			if err := php.ClearActive(); err != nil {
				return fmt.Errorf("failed to clear the active PHP link: %w", err)
			}
		}
		if err := php.RemoveVersion(version); err != nil {
			return err
		}
		if active {
			cfg.PHPVersion = ""
			cfg.PHPFullVersion = ""
			if err := cfg.Save(); err != nil {
				return err
			}
		}

		ui.Success(fmt.Sprintf("PHP %s removed", version))
		if active {
			ui.Info("Active PHP was cleared; run: gacor php use")
		}
		return nil
	},
}

func init() {
	phpCmd.AddCommand(phpCheckCmd, phpInstallCmd, phpRemoveCmd, phpUseCmd, phpUsePrereleaseCmd)
}
