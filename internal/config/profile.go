package config

const (
	ProfilePHPOnly       = 1
	ProfileDatabase      = 2
	ProfileDatabaseCache = 3
)

func ValidProfile(profile int) bool {
	return profile >= ProfilePHPOnly && profile <= ProfileDatabaseCache
}

func (c *Config) HasDatabase() bool {
	if len(c.Databases) > 0 {
		for _, db := range c.Databases {
			if db.Version != "" && db.Port > 0 {
				return true
			}
		}
	}
	return c.DatabaseEngine != "" || c.DatabaseVersion != "" || c.DatabasePort != 0
}

func (c *Config) HasCache() bool {
	return c.CacheVersion != ""
}

// DefaultProfile derives the initial profile from the configured services.
// Profile 3 takes precedence because it includes the database and cache.
func (c *Config) DefaultProfile() int {
	if c.HasCache() {
		return ProfileDatabaseCache
	}
	if c.HasDatabase() {
		return ProfileDatabase
	}
	return ProfilePHPOnly
}

// EffectiveProfile returns the explicitly selected profile, or the profile
// inferred from the configured services for older configuration files.
func (c *Config) EffectiveProfile() int {
	if ValidProfile(c.Profile) {
		return c.Profile
	}
	return c.DefaultProfile()
}

func ProfileLabel(profile int) string {
	switch profile {
	case ProfileDatabaseCache:
		return "PHP + Nginx + Database + Cache"
	case ProfileDatabase:
		return "PHP + Nginx + Database"
	default:
		return "PHP + Nginx"
	}
}

func ProfileSummary(profile int) string {
	switch profile {
	case ProfileDatabaseCache:
		return "PHP, Nginx, database, and cache"
	case ProfileDatabase:
		return "PHP, Nginx, and database"
	default:
		return "PHP and Nginx"
	}
}
