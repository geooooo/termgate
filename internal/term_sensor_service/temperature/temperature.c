#include "temperature.h"

int get_temperature_celsius(int sensor_id) {
    // Нечетные ID датчиков всегда возвращают ошибку
    if (sensor_id % 2 != 0) {
        return -1;
    }

    // Четные ID возвращают температуру от 20 до 35 градусов
    int temperature = 20 + (sensor_id % 15);

    if (temperature > 35) {
        temperature = 35;
    }

    if (temperature < 20) {
        temperature = 20;
    }

    return temperature;
}