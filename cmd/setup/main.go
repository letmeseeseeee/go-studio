package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/letmeseeseeee/go-studio/pkg/config"
)

func main() {
	gostudioDir := config.GetGoStudioHome()
	os.MkdirAll(gostudioDir, 0755)

	configPath := filepath.Join(gostudioDir, "config.json")

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		fmt.Println("Creating default config at", configPath)
		defaultConfig := `{
  "profile": "default",
  "gostudio_home": "` + gostudioDir + `",
  "provider": "openai",
  "model": "gpt-4",
  "providers": {
    "openai": {
      "api_key": "your-api-key-here",
      "base_url": "https://api.openai.com/v1",
      "model": "gpt-4"
    }
  }
}`
		os.WriteFile(configPath, []byte(defaultConfig), 0644)
	}

	fmt.Println("go-studio setup complete!")
	fmt.Println("Please edit", configPath, "to add your API key")
}
