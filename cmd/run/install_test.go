package cmd

import (
	"os"
	"testing"
)

func TestWitchesInstall(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	tmpDir := t.TempDir()
	origWd, _ := os.Getwd()
	defer os.Chdir(origWd)
	os.Chdir(tmpDir)

	os.WriteFile("go.mod", []byte("module test"), 0644)

	for _, driver := range []string{"mysql", "postgres", "mssql"} {
		t.Run(driver, func(t *testing.T) {
			WitchesInstall(driver)
		})
	}
}

func TestWitchesInstall_UnsupportedDriver(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	tmpDir := t.TempDir()
	origWd, _ := os.Getwd()
	defer os.Chdir(origWd)
	os.Chdir(tmpDir)

	os.WriteFile("go.mod", []byte("module test"), 0644)
	WitchesInstall("unsupported")
}
