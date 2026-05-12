package config

import (
	"errors"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

const defaultPollIntervalSec uint = 30

var (
	MissingConfigMqttBrokerError      = errors.New("env var MQTT_BROKER is required")
	MissingConfigMqttClientIdError    = errors.New("env var MQTT_CLIENT_ID is required")
	InvalidConfigPollIntervalSecError = errors.New("env var POLL_INTERVAL_SEC must be positive number")
)

type Config struct {
	mqttBroker      string
	mqttClientID    string
	pollIntervalSec uint
}

func NewConfig() (*Config, error) {
	_ = godotenv.Load()

	mqttBroker := os.Getenv("MQTT_BROKER")
	if mqttBroker == "" {
		return nil, MissingConfigMqttClientIdError
	}

	mqttClientID := os.Getenv("MQTT_CLIENT_ID")
	if mqttClientID == "" {
		return nil, MissingConfigMqttBrokerError
	}

	pollIntervalSec := defaultPollIntervalSec
	pollIntervalSecRaw := os.Getenv("POLL_INTERVAL_SEC")
	if pollIntervalSecRaw != "" {
		parsedValue, err := strconv.Atoi(pollIntervalSecRaw)

		if err != nil || parsedValue < 0 {
			return nil, InvalidConfigPollIntervalSecError
		}

		pollIntervalSec = uint(parsedValue)
	}

	return &Config{
		mqttBroker,
		mqttClientID,
		pollIntervalSec,
	}, nil
}

func (self *Config) MQTTBroker() string {
	return self.mqttBroker
}

func (self *Config) MQTTClientID() string {
	return self.mqttClientID
}

func (self *Config) PollIntervalSec() uint {
	return self.pollIntervalSec
}
