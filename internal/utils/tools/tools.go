package tools

import (
	"n9e-callback/internal/utils/zaplog"
	"os"

	"github.com/go-playground/validator/v10"
)

var (
	Validate = validator.New(validator.WithRequiredStructEnabled())
)

func EnsureDirectoryExists(path string) error {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		if err := os.MkdirAll(path, 0755); err != nil {
			zaplog.Logger.Errorf("failed to create directory %s, err: %s", path, err)
			return err
		}
		return nil
	} else if err != nil {
		zaplog.Logger.Errorf("failed to stat directory %s, err: %s", path, err)
		return err
	}

	return nil
}

func IsContains[T comparable](slice []T, item T) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
