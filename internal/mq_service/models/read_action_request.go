package models

type ReadActionRequest struct {
	Action   ActionType `json:"action"`
	SensorID uint       `json:"sensor_id"`
}
