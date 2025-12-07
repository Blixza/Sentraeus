package db

import "errors"

// ErrMissingDSN is returned when the DATABASE_URL environment variable is not set.
var ErrMissingDSN = errors.New("DATABASE_URL is not set")
