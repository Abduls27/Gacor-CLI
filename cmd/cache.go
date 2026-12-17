package cmd

import (
	"context"
	"errors"
	"fmt"
	"gacor/internal/cache"
	"gacor/internal/config"
	"gacor/internal/ui"

	"github.com/spf13/cobra"
)

var cacheCmd = &cobra.Command{
	Use:   "cache",
	Short: "Manage the Redis cache service",
}

func startCacheService(cfg *config.Config) error {
	if running, _ := cache.IsRunning(); running {
		if err := cache.Stop(); err != nil {
			return fmt.Errorf("failed to stop the running Redis process: %w", err)
		}
	}
	return cache.Start(cfg.CacheVersion, cfg.CachePort)
}

var cacheUseCmd = &cobra.Command{
	Use:   "use",
	Short: "Select a Redis version using the arrow keys",
	RunE: func(cmd *cobra.Command, args []string) error {
		ui.Info("Fetching Redis releases from GitHub...")
		releases, err := cache.FetchAvailableVersions()
		if err != nil {
			ui.Error(err.Error())
			return nil
		}

		cfg, err := config.Load()
		if err != nil {
			return err
		}
		firstCache := cfg.CacheVersion == ""
		previousProfile := cfg.EffectiveProfile()

		labels := make([]string, len(releases))
		for i, r := range releases {
			labels[i] = r.Version
			if cache.IsInstalled(r.Version) {
				labels[i] += " (installed)"
			}
			if cfg.CacheVersion == r.Version {
				labels[i] += " ◀ active"
			}
		}

		idx, err := ui.SelectIndexed("Select a Redis version:", labels)
		if err != nil {
			return err
		}
		if idx < 0 {
			ui.Warn("Cancelled")
			return nil
		}
		chosen := releases[idx]

		if !cache.IsInstalled(chosen.Version) {
			err := ui.RunWithProgress(func(onEvent func(ui.ProgressEvent)) error {
				return cache.Install(context.Background(), chosen, func(stage, label string, done, total int64) {
					onEvent(ui.ProgressEvent{Stage: stage, Label: label, Done: done, Total: total})
				})
			})
			if err != nil {
				return err
			}
		} else {
			ui.Info(fmt.Sprintf("Redis %s is already installed; skipping download", chosen.Version))
		}

		cfg.CacheVersion = chosen.Version
		if cfg.CachePort == 0 {
			cfg.CachePort = cache.DefaultPort
		}
		if err := cfg.Save(); err != nil {
			return err
		}
		if firstCache && previousProfile < config.ProfileDatabaseCache {
			if err := promptProfileChange(cfg, previousProfile, config.ProfileDatabaseCache); err != nil {
				return err
			}
		}

		if running, _ := cache.IsRunning(); running {
			ui.Info("Restarting Redis with the selected version...")
			if err := startCacheService(cfg); err != nil {
				return err
			}
			ui.Success(fmt.Sprintf("Redis %s restarted on port %d", chosen.Version, cfg.CachePort))
		}

		ui.Success(fmt.Sprintf("Redis %s set as the active version", chosen.Version))
		return nil
	},
}

var cacheStartCmd = &cobra.Command{
	Use:   "start",
	Short: "Start Redis on 127.0.0.1",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		if cfg.CacheVersion == "" {
			return fmt.Errorf("Redis version has not been selected. Run: gacor cache use")
		}
		if running, _ := cache.IsRunning(); running {
			ui.Info("Redis is already running")
			return nil
		}
		if err := cache.Start(cfg.CacheVersion, cfg.CachePort); err != nil {
			return err
		}
		ui.Success(fmt.Sprintf("Redis %s running on 127.0.0.1:%d", cfg.CacheVersion, cfg.CachePort))
		return nil
	},
}

var cacheStopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stop Redis",
	RunE: func(cmd *cobra.Command, args []string) error {
		if running, _ := cache.IsRunning(); !running {
			ui.Info("Redis is not running")
			return nil
		}
		if err := cache.Stop(); err != nil {
			return err
		}
		ui.Success("Redis stopped")
		return nil
	},
}

var cacheRemoveCmd = &cobra.Command{
	Use:   "remove",
	Short: "Remove the installed Redis cache",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		if cfg.CacheVersion == "" {
			ui.Warn("No Redis cache is configured")
			return nil
		}
		version := cfg.CacheVersion

		confirmed, err := ui.Confirm(fmt.Sprintf("Remove Redis %s? This will delete its installation files.", version))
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

		if running, _ := cache.IsRunning(); running {
			if err := cache.Stop(); err != nil {
				return fmt.Errorf("failed to stop Redis before removing it: %w", err)
			}
		}
		if err := cache.RemoveAll(); err != nil {
			return err
		}
		cfg.CacheVersion = ""
		cfg.CacheEngine = ""
		cfg.CachePort = 0
		if err := cfg.Save(); err != nil {
			return err
		}

		ui.Success(fmt.Sprintf("Redis %s removed", version))
		return nil
	},
}

var cacheStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show Redis status",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		running, pid := cache.IsRunning()
		version := cfg.CacheVersion
		if version == "" {
			version = "-"
		}
		ui.PrintCacheStatus(version, cfg.CachePort, running, pid)
		return nil
	},
}

func init() {
	cacheCmd.AddCommand(cacheStatusCmd, cacheStopCmd, cacheUseCmd, cacheStartCmd, cacheRemoveCmd)
}
