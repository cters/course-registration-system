package entity

import "time"

type DecisionTable struct {
	ID string
	Key string
	Name string
	Version string
	Content []byte
	Deployed bool
	LastUpdated time.Time
	Checksum string
}