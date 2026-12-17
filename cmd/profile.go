package cmd

import (
	"fmt"
	"gacor/internal/config"
	"gacor/internal/ui"
	"strconv"

	"github.com/spf13/cobra"
)

var profileCmd = &cobra.Command{
	Use:   "profile",
	Short: "Select which services gacor run starts",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		return selectProfile(cfg)
	},
}

var profileShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Show the active run profile",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		profile := cfg.EffectiveProfile()
		ui.Label("Profile", fmt.Sprintf("%d - %s", profile, config.ProfileLabel(profile)))
		ui.Label("Starts", config.ProfileSummary(profile))
		return nil
	},
}

var profileUseCmd = &cobra.Command{
	Use:   "use [1|2|3]",
	Short: "Set the run profile",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		if len(args) == 0 {
			return selectProfile(cfg)
		}
		profile, err := strconv.Atoi(args[0])
		if err != nil || !config.ValidProfile(profile) {
			return fmt.Errorf("invalid profile %q; choose 1, 2, or 3", args[0])
		}
		cfg.Profile = profile
		if err := cfg.Save(); err != nil {
			return err
		}
		ui.Success(fmt.Sprintf("Profile %d (%s) set as active", profile, config.ProfileLabel(profile)))
		return nil
	},
}

func selectProfile(cfg *config.Config) error {
	current := cfg.EffectiveProfile()
	labels := make([]string, 0, config.ProfileDatabaseCache)
	for profile := config.ProfilePHPOnly; profile <= config.ProfileDatabaseCache; profile++ {
		label := fmt.Sprintf("%d. %s", profile, config.ProfileLabel(profile))
		if profile == current {
			label += " ◀ active"
		}
		labels = append(labels, label)
	}
	idx, err := ui.SelectIndexed("Select a run profile:", labels)
	if err != nil {
		return err
	}
	if idx < 0 {
		ui.Warn("Cancelled")
		return nil
	}
	chosen := idx + 1
	cfg.Profile = chosen
	if err := cfg.Save(); err != nil {
		return err
	}
	ui.Success(fmt.Sprintf("Profile %d (%s) set as active", chosen, config.ProfileLabel(chosen)))
	return nil
}

// promptProfileChange asks the user whether to switch to targetProfile after
// first installing a database or cache. When declined, the previous profile is
// saved explicitly so later configuration changes do not silently change it.
func promptProfileChange(cfg *config.Config, previousProfile, targetProfile int) error {
	if previousProfile >= targetProfile {
		return nil
	}
	question := fmt.Sprintf("Change the default profile to %d (%s)?",
		targetProfile, config.ProfileLabel(targetProfile))
	confirmed, err := ui.Confirm(question)
	if err != nil {
		if err == ui.ErrPromptCancelled {
			cfg.Profile = previousProfile
			return cfg.Save()
		}
		return err
	}
	if confirmed {
		cfg.Profile = targetProfile
	} else {
		cfg.Profile = previousProfile
	}
	return cfg.Save()
}

func init() {
	profileCmd.AddCommand(profileShowCmd, profileUseCmd)
}
