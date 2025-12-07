package db

import "errors"

// ErrMissingDSN is returned when the database connection string (DSN) is not provided,
// usually because the DATABASE_URL environment variable is unset.
var ErrMissingDSN = errors.New("DATABASE_URL is not set")