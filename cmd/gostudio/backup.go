package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/letmeseeseeee/go-studio/pkg/config"
)

var backupCmd = &cobra.Command{
	Use:   "backup",
	Short: "Backup gostudio configuration and data",
	Long: `Create a backup of all gostudio data.

This command copies the entire gostudio home directory to a timestamped backup folder.
The backup includes:
  - Configuration file (config.json)
  - Skills (skills/)
  - Session database (sessions.db)
  - Log files (logs/)
  - SOUL.md, MEMORY.md, USER.md

Backup location: <home>/.gostudio_backup_YYYYMMDD_HHMMSS

Use 'gostudio stats' to check your current data status.`,
	Run: runBackup,
}

func init() {
	rootCmd.AddCommand(backupCmd)
}

func runBackup(cmd *cobra.Command, args []string) {
	gostudioDir := config.GetGoStudioHome()
	home, err := os.UserHomeDir()
	if err != nil {
		home = os.TempDir()
	}
	backupDir := filepath.Join(home, ".gostudio_backup_"+getTimestamp())

	fmt.Printf("Backing up %s to %s...\n", gostudioDir, backupDir)

	err = copyDirMigrate(gostudioDir, backupDir)
	if err != nil {
		fmt.Printf("Backup failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("✓ Backup completed!")
	fmt.Printf("Backup location: %s\n", backupDir)
}

func getTimestamp() string {
	t := time.Now()
	return fmt.Sprintf("%d%02d%02d_%02d%02d%02d",
		t.Year(), t.Month(), t.Day(),
		t.Hour(), t.Minute(), t.Second())
}

func copyDirMigrate(src, dest string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, _ := filepath.Rel(src, path)
		destPath := filepath.Join(dest, relPath)

		if info.IsDir() {
			return os.MkdirAll(destPath, 0755)
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(destPath, data, info.Mode())
	})
}
