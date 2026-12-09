package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

func LoadEnv() error {
	dir, err := os.Getwd()
	if err != nil {
		return err
	}

	for {
		envPath := filepath.Join(dir, ".env")

		// 1. 先检查当前目录有没有 .env
		if _, err := os.Stat(envPath); err == nil {
			return godotenv.Load(envPath)
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}

		// 2. 如果当前目录没有 .env，再检查是否到达项目根目录
		licensePath := filepath.Join(dir, "LICENSE")
		if _, err := os.Stat(licensePath); err == nil {
			return fmt.Errorf(".env not found before reaching LICENSE directory %s: %w", dir, os.ErrNotExist)
		}

		// 3. 继续往上一级目录找
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}

		dir = parent
	}

	return fmt.Errorf(".env file not found: %w", os.ErrNotExist)
}
