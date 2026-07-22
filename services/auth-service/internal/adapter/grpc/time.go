package grpc

import "time"

func timestampFromRFC3339(s string) (time.Time, error) {
	return time.Parse(time.RFC3339, s)
}
