package api

import (
	"database/sql"
	"time"
)

// Now returns the current time in UTC.
func Now() time.Time {
	//nolint:forbidigo // the one sanctioned call
	return time.Now().UTC()
}

// FromUnix converts Unix seconds to a UTC time.
func FromUnix(seconds int64) time.Time {
	//nolint:forbidigo // the one sanctioned call
	return time.Unix(seconds, 0).UTC()
}

// FromNullUnix is FromUnix for a nullable column: nil when it is NULL.
func FromNullUnix(value sql.NullInt64) *time.Time {
	if !value.Valid {
		return nil
	}

	parsed := FromUnix(value.Int64)

	return &parsed
}
