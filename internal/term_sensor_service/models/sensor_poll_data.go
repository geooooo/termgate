package models

import "time"

type SensorPollData struct {
	Temperature int
	SensorID    uint
	Timestamp   time.Time
	Error       error
}
