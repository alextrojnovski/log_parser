package output

import (
    "go_pet/models"
)

type Output interface {
    Write(entry models.LogEntry) error
    Close() error
}