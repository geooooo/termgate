package term_sensor_service

import (
	"time"

	"github.com/geooooo/termgate/internal/term_sensor_service/models"
	"github.com/geooooo/termgate/internal/term_sensor_service/temperature"
)

const sensorCount uint = 5

type TermSensorService struct {
	sensorCount uint
}

func NewTermSensorService() *TermSensorService {
	return &TermSensorService{
		sensorCount,
	}
}

func (self *TermSensorService) PollSensors() []models.SensorPollData {
	sensorsPollData := make([]models.SensorPollData, self.sensorCount)

	for i := range sensorsPollData {
		sensorId := uint(i) + 1
		timestamp := time.Now()
		temperature, err := temperature.GetTemperatureCelsius(sensorId)

		sensorsPollData[i] = models.SensorPollData{
			SensorID:    sensorId,
			Temperature: temperature,
			Timestamp:   timestamp,
			Error:       err,
		}
	}

	return sensorsPollData
}

func (self *TermSensorService) ReadSensor(request models.SensorReadRequest) (*models.SensorReadResponse, error) {
	temperature, err := temperature.GetTemperatureCelsius(request.SensorID)
	if err != nil {
		return nil, err
	}

	return &models.SensorReadResponse{
		SensorID:    request.SensorID,
		Temperature: temperature,
	}, nil
}
