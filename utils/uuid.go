package utils

import (
	"github.com/google/uuid"
)

// GenerateUUID creates new UUID string
func GenerateUUID() string {
	return uuid.New().String()
}
