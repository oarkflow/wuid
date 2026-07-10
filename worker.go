package wuid

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const DefaultWorkerIDEnv = "WUID_WORKER_ID"

// ParseWorkerID parses a coordinated ShortID worker ID in the range 0..1023.
func ParseWorkerID(s string) (uint16, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, ErrInvalidWorkerID
	}
	v, err := strconv.ParseUint(s, 10, 16)
	if err != nil || v > uint64(flakeMaxWorkerID) {
		return 0, ErrInvalidWorkerID
	}
	return uint16(v), nil
}

// WorkerIDFromEnv reads a coordinated worker ID from envName. If envName is
// empty, WUID_WORKER_ID is used. The value must be a decimal integer 0..1023.
func WorkerIDFromEnv(envName string) (uint16, error) {
	if envName == "" {
		envName = DefaultWorkerIDEnv
	}
	v, ok := os.LookupEnv(envName)
	if !ok {
		return 0, fmt.Errorf("wuid: %s is not set: %w", envName, ErrInvalidWorkerID)
	}
	return ParseWorkerID(v)
}

// NewFlakeFromEnv creates a ShortID generator from WUID_WORKER_ID or envName.
func NewFlakeFromEnv(envName string, options ...FlakeOption) (*Flake, error) {
	workerID, err := WorkerIDFromEnv(envName)
	if err != nil {
		return nil, err
	}
	return NewFlake(workerID, options...)
}
