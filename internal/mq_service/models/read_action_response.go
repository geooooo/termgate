package models

type ReadActionResponse struct {
	SensorID    uint `json:"sensor_id"`
	Temperature int  `json:"temperature"`
}
