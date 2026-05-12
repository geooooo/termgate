package term_sensor_service

import "github.com/geooooo/termgate/internal/term_sensor_service/models"

type ITermSensorService interface {
	ReadSensor(request models.SensorReadRequest) (*models.SensorReadResponse, error)
	PollSensors() []models.SensorPollData
}
