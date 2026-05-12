package models

type PollBatchItemError struct {
	SensorID  uint   `json:"sensor_id"`
	Timestamp int64  `json:"timestamp"`
	Error     string `json:"error"`
}
