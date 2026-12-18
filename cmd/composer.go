package cmd

import (
	"fmt"
	"gacor/internal/composer"
	"gacor/internal/ui"

	"github.com/spf13/cobra"
)

var composerCmd = &cobra.Command{
	Use:   "composer",
	Short: "Manage Composer",
}

// installComposerWithProgress shows a progress screen when Composer actually
// needs to be downloaded. Skipped installs (already present) return quickly.
func installComposerWithProgress() (bool, error) {
	if composer.IsAvailable() {
		return composer.Ensure()
	}
	installed := false
	err := ui.RunWithProgress(func(onEvent func(ui.ProgressEvent)) error {
		var installErr error
		installed, installErr = composer.EnsureWithProgress(func(stage, label string, done, total int64) {
			onEvent(ui.ProgressEvent{Stage: stage, Label: label, Done: done, Total: total})
		})
		return installErr
	})
	return installed, err
}

var composerInstallCmd = &cobra.Command{
	Use:   "install",
	Short: "Install Composer for the active PHP version",
	RunE: func(cmd *cobra.Command, args []string) error {
		installed, err := installComposerWithProgress()
		if err != nil {
			return err
		}
		if installed {
			ui.Success("Composer installed")
		} else {
			ui.Info("Composer is already available; skipping")
		}
		return nil
	},
}

var composerCheckCmd = &cobra.Command{
	Use:   "check",
	Short: "Check for and install the latest Composer version",
	RunE: func(cmd *cobra.Command, args []string) error {
		if !composer.IsManaged() {
			if composer.HasGlobal() {
				ui.Info("Composer is installed globally (not managed by GACOR)")
				ui.Info("Update it with: composer self-update")
				return nil
			}
			ui.Warn("Composer is not installed. Run: gacor composer install")
			return nil
		}

		ui.Info("Checking for updates...")
		current, err := composer.InstalledVersion()
		if err != nil {
			ui.Error(err.Error())
			return nil
		}
		latest, err := composer.FetchLatestVersion()
		if err != nil {
			ui.Error(err.Error())
			return nil
		}

		if !composer.IsNewer(latest.Version, current) {
			ui.Success(fmt.Sprintf("Composer %s is already up to date", current))
			return nil
		}

		label := fmt.Sprintf("Update Composer from %s to %s?", current, latest.Version)
		idx, err := ui.SelectIndexedWithSearch(label, []string{"Yes, update", "Cancel"}, false)
		if err != nil {
			return err
		}
		if idx != 0 {
			ui.Warn("Cancelled")
			return nil
		}

		err = ui.RunWithProgress(func(onEvent func(ui.ProgressEvent)) error {
			return composer.InstallVersion(latest, func(stage, label string, done, total int64) {
				onEvent(ui.ProgressEvent{Stage: stage, Label: label, Done: done, Total: total})
			})
		})
		if err != nil {
			return err
		}
		ui.Success(fmt.Sprintf("Composer %s installed and activated", latest.Version))
		return nil
	},
}

// ensureComposerAfterPHP installs Composer once a PHP runtime has become
// active. Failures are non-fatal so PHP selection still succeeds.
func ensureComposerAfterPHP() {
	installed, err := installComposerWithProgress()
	if err != nil {
		ui.Warn("Composer setup failed: " + err.Error())
		ui.Info("Retry with: gacor composer install")
		return
	}
	if installed {
		ui.Success("Composer installed")
	}
}

func init() {
	composerCmd.AddCommand(composerCheckCmd, composerInstallCmd)
}
