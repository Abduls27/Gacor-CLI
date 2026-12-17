package config

import "sort"

type DatabaseConfig struct {
	Version     string `json:"version"`
	Name        string `json:"name"`
	User        string `json:"user"`
	Port        int    `json:"port"`
	PasswordSet *bool  `json:"password_set,omitempty"`
}

func (c *Config) SetDatabase(engine string, db DatabaseConfig) {
	if c.Databases == nil {
		c.Databases = map[string]DatabaseConfig{}
	}
	c.Databases[engine] = db
}

func (c *Config) Database(engine string) (DatabaseConfig, bool) {
	if c.Databases == nil {
		return DatabaseConfig{}, false
	}
	db, ok := c.Databases[engine]
	return db, ok && db.Version != "" && db.Port > 0
}

// ActiveDatabaseConfig returns the selected database engine and its settings.
// Older configuration files with flat database_* fields are migrated on load.
func (c *Config) ActiveDatabaseConfig() (string, DatabaseConfig, bool) {
	if c.ActiveDatabase != "" {
		if db, ok := c.Database(c.ActiveDatabase); ok {
			return c.ActiveDatabase, db, true
		}
	}
	engines := make([]string, 0, len(c.Databases))
	for engine, db := range c.Databases {
		if db.Version != "" && db.Port > 0 {
			engines = append(engines, engine)
		}
	}
	if len(engines) == 0 {
		return "", DatabaseConfig{}, false
	}
	sort.Strings(engines)
	engine := engines[0]
	return engine, c.Databases[engine], true
}

func (c *Config) DatabaseEngines() []string {
	engines := make([]string, 0, len(c.Databases))
	for engine, db := range c.Databases {
		if db.Version != "" && db.Port > 0 {
			engines = append(engines, engine)
		}
	}
	sort.Strings(engines)
	return engines
}

// RemoveDatabase deletes the configured database entry and selects a remaining
// engine as active when the removed one was active.
func (c *Config) RemoveDatabase(engine string) {
	if c.Databases == nil {
		return
	}
	delete(c.Databases, engine)
	if _, ok := c.Database(c.ActiveDatabase); !ok {
		if engines := c.DatabaseEngines(); len(engines) > 0 {
			c.ActiveDatabase = engines[0]
		} else {
			c.ActiveDatabase = ""
		}
	}
}

func (c *Config) migrateLegacyDatabase() {
	if len(c.Databases) == 0 &&
		c.DatabaseEngine != "" && c.DatabaseVersion != "" && c.DatabasePort != 0 {
		c.SetDatabase(c.DatabaseEngine, DatabaseConfig{
			Version: c.DatabaseVersion,
			Name:    c.DatabaseName,
			User:    c.DatabaseUser,
			Port:    c.DatabasePort,
		})
		if c.ActiveDatabase == "" {
			c.ActiveDatabase = c.DatabaseEngine
		}
	}
	if len(c.Databases) > 0 {
		c.DatabaseEngine = ""
		c.DatabaseVersion = ""
		c.DatabaseName = ""
		c.DatabaseUser = ""
		c.DatabasePort = 0
	}
}
