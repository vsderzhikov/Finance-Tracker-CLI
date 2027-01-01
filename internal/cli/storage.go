package cli

import "github.com/vsderzhikov/Finance-Tracker-CLI/internal/tracker"

type Storage interface {
	Load() (*tracker.Journal, error)
	Save(*tracker.Journal) error
}
