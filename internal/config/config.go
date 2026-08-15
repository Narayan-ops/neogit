package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	Backend   string
	Author    string
	Email     string
	RepoPath  string
}

const (
	BackendFilesystem = "filesystem"
	BackendSQLite     = "sqlite"
)

func LoadConfig(repoPath string) (*Config, error) {
	configPath := filepath.Join(repoPath, ".neogit", "config")
	
	content, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			// Return default config
			return &Config{
				Backend:  BackendFilesystem,
				Author:   os.Getenv("GIT_AUTHOR_NAME"),
				Email:    os.Getenv("GIT_AUTHOR_EMAIL"),
				RepoPath: repoPath,
			}, nil
		}
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	config := &Config{
		RepoPath: repoPath,
	}

	lines := strings.Split(string(content), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		switch key {
		case "backend":
			config.Backend = value
		case "author":
			config.Author = value
		case "email":
			config.Email = value
		}
	}

	// Set defaults if not in file
	if config.Author == "" {
		config.Author = os.Getenv("GIT_AUTHOR_NAME")
	}
	if config.Email == "" {
		config.Email = os.Getenv("GIT_AUTHOR_EMAIL")
	}
	if config.Backend == "" {
		config.Backend = BackendFilesystem
	}

	return config, nil
}

func (c *Config) Save() error {
	configPath := filepath.Join(c.RepoPath, ".neogit", "config")
	
	var content strings.Builder
	
	content.WriteString(fmt.Sprintf("backend=%s\n", c.Backend))
	if c.Author != "" {
		content.WriteString(fmt.Sprintf("author=%s\n", c.Author))
	}
	if c.Email != "" {
		content.WriteString(fmt.Sprintf("email=%s\n", c.Email))
	}

	if err := os.MkdirAll(filepath.Dir(configPath), 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	return os.WriteFile(configPath, []byte(content.String()), 0644)
}

func (c *Config) SetBackend(backend string) error {
	if backend != BackendFilesystem && backend != BackendSQLite {
		return fmt.Errorf("invalid backend: %s (must be 'filesystem' or 'sqlite')", backend)
	}
	c.Backend = backend
	return c.Save()
}

func (c *Config) SetAuthor(author string) error {
	c.Author = author
	return c.Save()
}

func (c *Config) SetEmail(email string) error {
	c.Email = email
	return c.Save()
}
