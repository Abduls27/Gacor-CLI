package cmd

import (
	"errors"
	"fmt"
	"gacor/internal/config"
	"gacor/internal/nginx"
	"gacor/internal/process"
	"gacor/internal/ui"
	"sort"

	"github.com/spf13/cobra"
)

var nginxCmd = &cobra.Command{
	Use:   "nginx",
	Short: "Manage Nginx versions",
}

var nginxUseCmd = &cobra.Command{
	Use:   "use",
	Short: "Select an Nginx version using the arrow keys",
	RunE: func(cmd *cobra.Command, args []string) error {
		ui.Info("Fetching Nginx versions from nginx.org...")
		versions, err := nginx.FetchAvailableVersions()
		if err != nil {
			ui.Error(err.Error())
			return nil
		}

		cfg, err := config.Load()
		if err != nil {
			return err
		}

		items := nginx.SortedVersions(versions)
		labels := make([]string, len(items))
		for i, v := range items {
			labels[i] = v
			if nginx.IsInstalled(v) {
				labels[i] += " (installed)"
			}
			if cfg.NginxVersion == v {
				labels[i] += " ◀ active"
			}
		}

		idx, err := ui.SelectIndexed("Select an Nginx version:", labels)
		if err != nil {
			return err
		}
		if idx < 0 {
			ui.Warn("Cancelled")
			return nil
		}
		chosen := items[idx]

		if !nginx.IsInstalled(chosen) {
			err := ui.RunWithProgress(func(onEvent func(ui.ProgressEvent)) error {
				return nginx.DownloadFromURL(chosen, versions[chosen], func(stage, label string, done, total int64) {
					onEvent(ui.ProgressEvent{Stage: stage, Label: label, Done: done, Total: total})
				})
			})
			if err != nil {
				return err
			}
		} else {
			ui.Info(fmt.Sprintf("Nginx %s is already installed; skipping download", chosen))
		}

		cfg.NginxVersion = chosen
		if err := cfg.Save(); err != nil {
			return err
		}
		ui.Success(fmt.Sprintf("Nginx %s set as the active version", chosen))
		return nil
	},
}

var nginxInstallCmd = &cobra.Command{
	Use:   "install [version]",
	Short: "Install a specific Nginx version",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ui.Info("Fetching download URLs from nginx.org...")
		versions, err := nginx.FetchAvailableVersions()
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
			items := nginx.SortedVersions(versions)
			labels := make([]string, len(items))
			for i, v := range items {
				labels[i] = v
				if nginx.IsInstalled(v) {
					labels[i] += " (installed)"
				}
				if cfg.NginxVersion == v {
					labels[i] += " ◀ active"
				}
			}
			idx, err := ui.SelectIndexed("Select an Nginx version:", labels)
			if err != nil {
				return err
			}
			if idx < 0 {
				ui.Warn("Cancelled")
				return nil
			}
			version = items[idx]
		}
		if nginx.IsInstalled(version) {
			ui.Info(fmt.Sprintf("Nginx %s is already installed", version))
			return nil
		}
		url, ok := versions[version]
		if !ok {
			return fmt.Errorf("Nginx version %s was not found", version)
		}

		cfg, err := config.Load()
		if err != nil {
			return err
		}

		if err := ui.RunWithProgress(func(onEvent func(ui.ProgressEvent)) error {
			return nginx.DownloadFromURL(version, url, func(stage, label string, done, total int64) {
				onEvent(ui.ProgressEvent{Stage: stage, Label: label, Done: done, Total: total})
			})
		}); err != nil {
			return err
		}

		if cfg.NginxVersion == "" {
			cfg.NginxVersion = version
			if err := cfg.Save(); err != nil {
				return err
			}
			ui.Success(fmt.Sprintf("Nginx %s installed and activated", version))
			return nil
		}

		ui.Success(fmt.Sprintf("Nginx %s installed", version))
		ui.Info("Run: gacor nginx use to activate it")
		return nil
	},
}

var nginxCheckCmd = &cobra.Command{
	Use:   "check",
	Short: "Check for and install the latest Nginx version",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		if cfg.NginxVersion == "" {
			ui.Warn("No active Nginx version is configured")
			return nil
		}

		ui.Info("Checking for updates...")
		versions, err := nginx.FetchAvailableVersions()
		if err != nil {
			ui.Error(err.Error())
			return nil
		}

		sorted := nginx.SortedVersions(versions)
		if len(sorted) == 0 {
			ui.Warn("No Nginx versions were found on nginx.org")
			return nil
		}
		latest := sorted[0]

		if latest == cfg.NginxVersion {
			ui.Success(fmt.Sprintf("Nginx %s is already up to date", cfg.NginxVersion))
			return nil
		}

		label := fmt.Sprintf("Update Nginx from %s to %s?", cfg.NginxVersion, latest)
		idx, err := ui.SelectIndexedWithSearch(label, []string{"Yes, update", "Cancel"}, false)
		if err != nil {
			return err
		}
		if idx != 0 {
			ui.Warn("Cancelled")
			return nil
		}

		if running, _ := process.IsRunning("nginx"); running {
			ui.Warn("Nginx is running. Run 'gacor stop' before updating.")
			return nil
		}

		oldVersion := cfg.NginxVersion

		err = ui.RunWithProgress(func(onEvent func(ui.ProgressEvent)) error {
			return nginx.DownloadFromURL(latest, versions[latest], func(stage, label string, done, total int64) {
				onEvent(ui.ProgressEvent{Stage: stage, Label: label, Done: done, Total: total})
			})
		})
		if err != nil {
			return err
		}

		cfg.NginxVersion = latest
		if err := cfg.Save(); err != nil {
			return err
		}

		if err := nginx.RemoveVersion(oldVersion); err != nil {
			ui.Warn(fmt.Sprintf("Failed to remove old version %s: %s", oldVersion, err))
		} else {
			ui.Info(fmt.Sprintf("Nginx %s removed", oldVersion))
		}

		ui.Success(fmt.Sprintf("Nginx %s installed and activated", latest))
		return nil
	},
}

var nginxRemoveCmd = &cobra.Command{
	Use:   "remove",
	Short: "Remove an installed Nginx version",
	RunE: func(cmd *cobra.Command, args []string) error {
		installed, err := nginx.InstalledVersions()
		if err != nil {
			return err
		}
		if len(installed) == 0 {
			ui.Warn("No Nginx versions are installed")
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
			if cfg.NginxVersion == version {
				labels[i] += " ◀ active"
			}
		}

		idx, err := ui.SelectIndexed("Select an Nginx version to remove:", labels)
		if err != nil {
			return err
		}
		if idx < 0 {
			ui.Warn("Cancelled")
			return nil
		}
		version := installed[idx]
		active := cfg.NginxVersion == version

		confirmed, err := ui.Confirm(fmt.Sprintf("Remove Nginx %s? This will delete its installation files.", version))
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
			if running, _ := process.IsRunning("nginx"); running {
				if err := process.Stop("nginx"); err != nil {
					return fmt.Errorf("failed to stop Nginx before removing it: %w", err)
				}
			}
		}
		if err := nginx.RemoveVersion(version); err != nil {
			return err
		}
		if active {
			cfg.NginxVersion = ""
			if err := cfg.Save(); err != nil {
				return err
			}
		}

		ui.Success(fmt.Sprintf("Nginx %s removed", version))
		if active {
			ui.Info("Active Nginx version was cleared; run: gacor nginx use")
		}
		return nil
	},
}

func init() {
	nginxCmd.AddCommand(nginxCheckCmd, nginxInstallCmd, nginxRemoveCmd, nginxUseCmd)
}
