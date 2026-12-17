package database

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRemoveInstance(t *testing.T) {
	t.Setenv("GACOR_HOME", t.TempDir())

	instance := Instance{
		Engine:  MySQL,
		Version: "8.4.5",
		Name:    "app",
		User:    "gacor",
		Port:    3306,
	}
	installFile := filepath.Join(databaseInstallDir(instance), ".gacor-installed")
	dataFile := filepath.Join(dataDirectory(instance.Engine, instance.Version), "data.file")
	confFile := configPath(instance.Engine, instance.Version)
	archiveFile := databaseInstallDir(instance) + ".zip"
	for _, file := range []string{installFile, dataFile, confFile, archiveFile} {
		if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte("test"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	if err := RemoveInstance(instance); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{
		databaseInstallDir(instance),
		dataDirectory(instance.Engine, instance.Version),
		confFile,
		archiveFile,
	} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("%s still exists after RemoveInstance: %v", path, err)
		}
	}
}
