package temperature

/*
#include "temperature.h"
*/
import "C"

import "errors"

var TemperatureSensorError = errors.New("cannot read temperature from sensor")

func GetTemperatureCelsius(sensorID uint) (int, error) {
	if temperatue := int(C.get_temperature_celsius(C.int(sensorID))); temperatue == -1 {
		return 0, TemperatureSensorError
	} else {
		return temperatue, nil
	}
}
