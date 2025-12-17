package events

import "time"

// StatusEvent represents a notification that a service's health status has changed.
type StatusEvent struct {
	ServiceName string `json:"service_name"`
	ServiceURL  string `json:"service_url"`
	OldStatus   string `json:"old_status"`
	NewStatus   string `json:"new_status"`
	Timestamp   time.Time `json:"timestamp"`
	Message     string `json:"message"`
}