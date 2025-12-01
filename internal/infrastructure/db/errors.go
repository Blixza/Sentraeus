package db

import "errors"

var ErrMissingDSN = errors.New("DATABASE_URL is not set")