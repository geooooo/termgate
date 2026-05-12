package models

type PollBatchItemOk struct {
	SensorID    uint  `json:"sensor_id"`
	Timestamp   int64 `json:"timestamp"`
	Temperature int   `json:"temperature"`
}
