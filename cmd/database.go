package cmd

import (
	"context"
	"errors"
	"fmt"
	"gacor/internal/config"
	"gacor/internal/database"
	"gacor/internal/ui"
	"sort"
	"strings"

	"github.com/spf13/cobra"
)

var databaseInstallCmd = &cobra.Command{
	Use:   "install",
	Short: "Select and install MySQL, MariaDB, or PostgreSQL",
	RunE: func(cmd *cobra.Command, args []string) error {
		engineLabels := make([]string, 0, len(database.Engines()))
		engines := database.Engines()
		for _, engine := range engines {
			engineLabels = append(engineLabels, engine.String())
		}
		engineIndex, err := ui.SelectIndexed("Select a database:", engineLabels)
		if err != nil {
			return err
		}
		if engineIndex < 0 {
			ui.Warn("Cancelled")
			return nil
		}
		engine := engines[engineIndex]

		ui.Info("Fetching official " + engine.String() + " versions...")
		releases, err := database.FetchAvailableVersions(engine)
		if err != nil {
			return err
		}
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		firstDatabase := !cfg.HasDatabase()
		previousProfile := cfg.EffectiveProfile()
		activeEngine, activeDB, hasActiveDatabase := cfg.ActiveDatabaseConfig()
		labels := make([]string, len(releases))
		for i, release := range releases {
			labels[i] = release.Version
			if database.IsInstalled(engine, release.Version) {
				labels[i] += " (installed)"
			}
			if hasActiveDatabase && activeEngine == string(engine) && activeDB.Version == release.Version {
				labels[i] += " ◀ active"
			}
		}
		releaseIndex, err := ui.SelectIndexed("Select a "+engine.String()+" version:", labels)
		if err != nil {
			return err
		}
		if releaseIndex < 0 {
			ui.Warn("Cancelled")
			return nil
		}
		release := releases[releaseIndex]
		if database.IsInstalled(engine, release.Version) {
			ui.Info(fmt.Sprintf("%s %s is already installed. Use `gacor database start|stop|status` to manage it.", engine.String(), release.Version))
			return nil
		}

		instance, password, err := promptDatabaseSetup(engine, release.Version)
		if err != nil {
			if errors.Is(err, ui.ErrPromptCancelled) {
				ui.Warn("Cancelled")
				return nil
			}
			return err
		}
		if old, oldErr := configuredDatabase(); oldErr == nil && database.IsRunning(old) {
			ui.Info(fmt.Sprintf("Stopping running %s before installing %s...", old.Engine.String(), engine.String()))
			if err := stopDatabase(old); err != nil {
				return err
			}
		}
		if database.PortInUse(instance.Port) {
			return fmt.Errorf("port %d is already in use; stop other services on this port before installing", instance.Port)
		}

		err = ui.RunWithProgressContext(func(ctx context.Context, onEvent func(ui.ProgressEvent)) error {
			_, installErr := database.InstallArchive(ctx, release, engine, func(stage, label string, done, total int64) {
				onEvent(ui.ProgressEvent{Stage: stage, Label: label, Done: done, Total: total})
			})
			if installErr != nil {
				return installErr
			}
			if err := saveDatabaseSelection(cfg, instance, password); err != nil {
				return err
			}
			return database.InitializeAndStart(ctx, instance, password, func(stage, label string) {
				onEvent(ui.ProgressEvent{Stage: stage, Label: label})
			})
		})
		if err != nil {
			return err
		}

		ui.DatabaseSummary(engine.String(), release.Version, "127.0.0.1", instance.Port, instance.Name, instance.User, password)
		if firstDatabase {
			if err := promptProfileChange(cfg, previousProfile, config.ProfileDatabase); err != nil {
				return err
			}
		}
		return nil

	},
}

var databaseCmd = &cobra.Command{
	Use:     "database",
	Aliases: []string{"db"},
	Short:   "Manage the local database",
}

var databaseUseCmd = &cobra.Command{
	Use:   "use",
	Short: "Select which installed database is used by gacor run",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}

		activeEngine, activeDB, hasActive := cfg.ActiveDatabaseConfig()
		options := make([]string, 0)
		labels := make([]string, 0)
		seen := map[string]bool{}
		addOption := func(engineKey, displayName string) {
			entry, ok := cfg.Database(engineKey)
			if !ok || seen[engineKey] {
				return
			}
			seen[engineKey] = true
			options = append(options, engineKey)
			label := fmt.Sprintf("%s %s - port %d", displayName, entry.Version, entry.Port)
			if hasActive && engineKey == activeEngine {
				label += " ◀ active"
			}
			labels = append(labels, label)
		}
		for _, engine := range database.Engines() {
			key := string(engine)
			addOption(key, engine.String())
		}
		remaining := cfg.DatabaseEngines()
		sort.Strings(remaining)
		for _, key := range remaining {
			addOption(key, key)
		}

		if len(options) == 0 {
			ui.Warn("No database has been installed. Run: gacor database install")
			return nil
		}

		idx, err := ui.SelectIndexed("Select the active database:", labels)
		if err != nil {
			return err
		}
		if idx < 0 {
			ui.Warn("Cancelled")
			return nil
		}
		chosenKey := options[idx]
		if hasActive && chosenKey == activeEngine {
			ui.Info(fmt.Sprintf("%s %s is already the active database", database.Engine(activeEngine).String(), activeDB.Version))
			return nil
		}

		chosenDB, _ := cfg.Database(chosenKey)
		newInstance := instanceFromConfig(chosenKey, chosenDB)

		oldRunning := false
		var oldInstance database.Instance
		if hasActive {
			oldInstance = instanceFromConfig(activeEngine, activeDB)
			oldRunning = database.IsRunning(oldInstance)
		}
		if oldRunning {
			ui.Info(fmt.Sprintf("Stopping running %s...", oldInstance.Engine.String()))
			if err := stopDatabase(oldInstance); err != nil {
				return err
			}
		}

		cfg.ActiveDatabase = chosenKey
		if err := cfg.Save(); err != nil {
			return err
		}

		if oldRunning {
			ui.Info(fmt.Sprintf("Starting %s %s...", newInstance.Engine.String(), newInstance.Version))
			if err := database.Start(newInstance); err != nil {
				return err
			}
			ui.Success(fmt.Sprintf("%s %s is now the active database on 127.0.0.1:%d",
				newInstance.Engine.String(), newInstance.Version, newInstance.Port))
			return nil
		}

		ui.Success(fmt.Sprintf("%s %s set as the active database",
			newInstance.Engine.String(), newInstance.Version))
		return nil
	},
}

var databaseRemoveCmd = &cobra.Command{
	Use:   "remove",
	Short: "Remove an installed database engine",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		engines := cfg.DatabaseEngines()
		if len(engines) == 0 {
			ui.Warn("No database has been installed")
			return nil
		}
		activeEngine, _, hasActive := cfg.ActiveDatabaseConfig()

		chosenKey := engines[0]
		if len(engines) > 1 {
			options := make([]string, 0, len(engines))
			labels := make([]string, 0, len(engines))
			for _, engineKey := range engines {
				entry, ok := cfg.Database(engineKey)
				if !ok {
					continue
				}
				options = append(options, engineKey)
				label := fmt.Sprintf("%s %s - port %d", database.Engine(engineKey).String(), entry.Version, entry.Port)
				if hasActive && engineKey == activeEngine {
					label += " ◀ active"
				}
				labels = append(labels, label)
			}
			idx, err := ui.SelectIndexed("Select a database to remove:", labels)
			if err != nil {
				return err
			}
			if idx < 0 {
				ui.Warn("Cancelled")
				return nil
			}
			chosenKey = options[idx]
		}
		chosenDB, _ := cfg.Database(chosenKey)
		instance := instanceFromConfig(chosenKey, chosenDB)

		confirmed, err := ui.Confirm(fmt.Sprintf(
			"Remove %s %s? This will delete its binaries, data, and configuration.",
			instance.Engine.String(), instance.Version))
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

		if hasActive && chosenKey == activeEngine && database.IsRunning(instance) {
			if err := stopDatabase(instance); err != nil {
				return fmt.Errorf("failed to stop %s before removing it: %w", instance.Engine.String(), err)
			}
		}
		if err := database.RemoveInstance(instance); err != nil {
			return err
		}
		cfg.RemoveDatabase(chosenKey)
		if err := cfg.Save(); err != nil {
			return err
		}

		ui.Success(fmt.Sprintf("%s %s removed", instance.Engine.String(), instance.Version))
		if hasActive && chosenKey == activeEngine {
			if cfg.ActiveDatabase != "" {
				ui.Info(fmt.Sprintf("Active database switched to %s", database.Engine(cfg.ActiveDatabase).String()))
			} else {
				ui.Info("No active database remains; run: gacor database install")
			}
		}
		return nil
	},
}

var databaseStartCmd = &cobra.Command{
	Use:   "start",
	Short: "Start the selected database",
	RunE: func(cmd *cobra.Command, args []string) error {
		instance, err := configuredDatabase()
		if err != nil {
			return err
		}
		if database.IsRunning(instance) {
			ui.Info(instance.Engine.String() + " is already running")
			return nil
		}
		if err := database.Start(instance); err != nil {
			return err
		}
		ui.Success(instance.Engine.String() + " is running at 127.0.0.1:" + fmt.Sprint(instance.Port))
		return nil
	},
}

var databaseShowCmd = &cobra.Command{
	Use:   "show [name]",
	Short: "View and manage databases on the selected server",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		instance, entry, err := configuredDatabaseDetails()
		if err != nil {
			if errors.Is(err, errNoDatabaseConfigured) {
				ui.Warn("No database has been selected. Run: gacor database install")
				return nil
			}
			return err
		}
		if !database.IsRunning(instance) {
			ui.Info(instance.Engine.String() + " is not running; starting...")
			if err := database.Start(instance); err != nil {
				return err
			}
			ui.Success(instance.Engine.String() + " is running at 127.0.0.1:" + fmt.Sprint(instance.Port))
		}
		if len(args) == 0 {
			return manageDatabases(instance, entry)
		}
		if err := database.ValidateSetup(instance.Engine, args[0], instance.User); err != nil {
			return err
		}
		password, err := databaseAdminPassword(instance, entry)
		if err != nil {
			if errors.Is(err, ui.ErrPromptCancelled) {
				ui.Warn("Cancelled")
				return nil
			}
			return err
		}
		if err := database.CreateDatabase(instance, args[0], password); err != nil {
			return err
		}
		ui.Success(fmt.Sprintf("Database %s created successfully; use the %s user", args[0], instance.User))
		return nil
	},
}

func manageDatabases(instance database.Instance, entry config.DatabaseConfig) error {
	password, err := databaseAdminPassword(instance, entry)
	if err != nil {
		if errors.Is(err, ui.ErrPromptCancelled) {
			return nil
		}
		return err
	}

	for {
		databases, err := database.ListDatabases(instance, password)
		if err != nil {
			return err
		}
		entries := make([]ui.DatabaseEntry, len(databases))
		for i, item := range databases {
			entries[i] = ui.DatabaseEntry{Name: item.Name, User: item.User, Port: item.Port}
		}
		result, err := ui.DatabaseManager(instance.Engine.String(), instance.Version,
			instance.User, instance.Port, entries)
		if err != nil {
			return err
		}

		switch result.Action {
		case ui.DatabaseActionCreate:
			name, err := ui.PromptInput("New database name:", false)
			if err != nil {
				if errors.Is(err, ui.ErrPromptCancelled) {
					continue
				}
				return err
			}
			if err := database.CreateDatabase(instance, name, password); err != nil {
				ui.Error(err.Error())
				continue
			}
			ui.Success(fmt.Sprintf("Database %s created successfully; use the %s user", name, instance.User))

		case ui.DatabaseActionDelete:
			confirmed, err := ui.Confirm(fmt.Sprintf("Delete database %q? This action cannot be undone.", result.DatabaseName))
			if err != nil {
				if errors.Is(err, ui.ErrPromptCancelled) {
					continue
				}
				return err
			}
			if !confirmed {
				continue
			}
			if err := database.DeleteDatabase(instance, result.DatabaseName, password); err != nil {
				ui.Error(err.Error())
				continue
			}
			ui.Success(fmt.Sprintf("Database %s deleted successfully", result.DatabaseName))

		default:
			return nil
		}
	}
}

var databaseStopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stop the running database",
	RunE: func(cmd *cobra.Command, args []string) error {
		instance, err := configuredDatabase()
		if err != nil {
			return err
		}
		if !database.IsRunning(instance) {
			ui.Info(instance.Engine.String() + " is not running")
			return nil
		}
		if err := stopDatabase(instance); err != nil {
			if errors.Is(err, ui.ErrPromptCancelled) {
				ui.Warn("Cancelled")
				return nil
			}
			return err
		}
		ui.Success(instance.Engine.String() + " stopped")
		return nil
	},
}

var databaseStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show the selected database status",
	RunE: func(cmd *cobra.Command, args []string) error {
		instance, err := configuredDatabase()
		if err != nil {
			if errors.Is(err, errNoDatabaseConfigured) {
				ui.Warn("No database has been selected. Run: gacor database install")
				return nil
			}
			return err
		}
		state := "STOPPED"
		if database.IsRunning(instance) {
			state = "RUNNING"
		}
		ui.Label("Database", instance.Engine.String()+" "+instance.Version)
		ui.Label("Status", state)
		ui.Label("Host", fmt.Sprintf("127.0.0.1:%d", instance.Port))
		ui.Label("Database", instance.Name)
		ui.Label("User", instance.User)
		return nil
	},
}

var errNoDatabaseConfigured = errors.New("database is not configured")

func promptDatabaseSetup(engine database.Engine, version string) (database.Instance, string, error) {
	name, err := ui.PromptInput("New database name:", false)
	if err != nil {
		return database.Instance{}, "", err
	}
	user, err := ui.PromptInput("Database username:", false)
	if err != nil {
		return database.Instance{}, "", err
	}
	password, err := ui.PromptInput("Database user password (leave blank for no password):", true)
	if err != nil {
		return database.Instance{}, "", err
	}
	confirmation, err := ui.PromptInput("Confirm password (leave blank for no password):", true)
	if err != nil {
		return database.Instance{}, "", err
	}
	if strings.TrimSpace(name) == "" || strings.TrimSpace(user) == "" {
		return database.Instance{}, "", fmt.Errorf("database name and username are required")
	}
	if err := database.ValidateSetup(engine, name, user); err != nil {
		return database.Instance{}, "", err
	}
	if err := validateDatabasePassword(password); err != nil {
		return database.Instance{}, "", err
	}
	if password != confirmation {
		return database.Instance{}, "", fmt.Errorf("passwords do not match")
	}
	return database.Instance{
		Engine:  engine,
		Version: version,
		Name:    name,
		User:    user,
		Port:    database.DefaultPort(engine),
	}, password, nil
}

func validateDatabasePassword(password string) error {
	if password != "" && len(password) < 4 {
		return fmt.Errorf("password must be at least 4 characters or left blank")
	}
	if strings.ContainsAny(password, "\x00\r\n") {
		return fmt.Errorf("password must not contain NUL or newline characters")
	}
	return nil
}

func configuredDatabase() (database.Instance, error) {
	instance, _, err := configuredDatabaseDetails()
	return instance, err
}

func configuredDatabaseDetails() (database.Instance, config.DatabaseConfig, error) {
	cfg, err := config.Load()
	if err != nil {
		return database.Instance{}, config.DatabaseConfig{}, err
	}
	engine, entry, ok := cfg.ActiveDatabaseConfig()
	if !ok {
		return database.Instance{}, config.DatabaseConfig{}, errNoDatabaseConfigured
	}
	return instanceFromConfig(engine, entry), entry, nil
}

func instanceFromConfig(engine string, entry config.DatabaseConfig) database.Instance {
	return database.Instance{
		Engine:  database.Engine(engine),
		Version: entry.Version,
		Name:    entry.Name,
		User:    entry.User,
		Port:    entry.Port,
	}
}

func saveDatabaseSelection(cfg *config.Config, instance database.Instance, password string) error {
	passwordSet := password != ""
	cfg.SetDatabase(string(instance.Engine), config.DatabaseConfig{
		Version:     instance.Version,
		Name:        instance.Name,
		User:        instance.User,
		Port:        instance.Port,
		PasswordSet: &passwordSet,
	})
	cfg.ActiveDatabase = string(instance.Engine)
	return cfg.Save()
}

func databaseAdminPassword(instance database.Instance, entry config.DatabaseConfig) (string, error) {
	if entry.PasswordSet != nil && !*entry.PasswordSet {
		return "", nil
	}
	if entry.PasswordSet == nil {
		if _, err := database.ListDatabases(instance, ""); err == nil {
			return "", nil
		}
	}
	return ui.PromptInput("Database administrator password:", true)
}

func stopDatabase(instance database.Instance) error {
	return database.Stop(instance, "")
}

func init() {
	databaseCmd.AddCommand(databaseInstallCmd, databaseRemoveCmd, databaseShowCmd, databaseStatusCmd, databaseUseCmd, databaseStartCmd, databaseStopCmd)
}
