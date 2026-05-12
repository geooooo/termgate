package mq_service

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/geooooo/termgate/internal/config"
	"github.com/geooooo/termgate/internal/logger"
	"github.com/geooooo/termgate/internal/mq_service/models"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

const (
	controlTopic = "gateway/control/#"
	dataTopic    = "gateway/data"
	batchTopic   = "gateway/batch"

	retryIntervalSec        = 1 * time.Second
	delayBeforeDisconnectMs = 300
)

var (
	MQConnectionError              = errors.New("cannot connect to MQ")
	MQUnsubscribeControlTopicError = errors.New("cannot unsibscribe from MQ control topic")
	MQSubscribeControlTopicError   = errors.New("cannot subscribe to MQ control topic")
)

type MQService struct {
	config *config.Config
	logger logger.ILogger
	client mqtt.Client
}

func NewMQService(config *config.Config, logger logger.ILogger) *MQService {
	options := mqtt.NewClientOptions()
	options.AddBroker(config.MQTTBroker())
	options.SetClientID(config.MQTTClientID())
	options.SetAutoReconnect(true)
	options.SetConnectRetry(true)
	options.SetConnectRetryInterval(retryIntervalSec)

	return &MQService{
		config,
		logger,
		mqtt.NewClient(options),
	}
}

func (self *MQService) Connect() error {
	token := self.client.Connect()
	token.Wait()
	if token.Error() != nil {
		return MQConnectionError
	}

	self.waitConnection()

	return nil
}

func (self *MQService) Close() error {
	if !self.client.IsConnected() {
		return nil
	}

	var err error

	token := self.client.Unsubscribe(controlTopic)
	token.Wait()
	if token.Error() != nil {
		err = MQUnsubscribeControlTopicError
	}

	self.client.Disconnect(delayBeforeDisconnectMs)

	return err
}

func (self *MQService) SubscribeToActions(handler ActionHandlerFn) error {
	token := self.client.Subscribe(controlTopic, 1, self.handleActions(handler))
	token.Wait()
	if token.Error() != nil {
		return MQSubscribeControlTopicError
	}

	self.logger.Log("subscribed to MQ control topic")

	return nil
}

func (self *MQService) SendAction(action models.ActionResponse) error {
	message, err := json.Marshal(action)
	if err != nil {
		return fmt.Errorf("encode action error: %v", err)
	}

	token := self.client.Publish(dataTopic, 1, false, message)
	token.Wait()
	if err := token.Error(); err != nil {
		return fmt.Errorf("publish action to MQ error: %v", err)
	}

	self.logger.Log(fmt.Sprintf("publish action to MQ ok: %#v", action))

	return nil
}

func (self *MQService) SendPollBatch(pollBatch []models.PollBatchItem) error {
	message, err := json.Marshal(pollBatch)
	if err != nil {
		return fmt.Errorf("encode poll batch error: %v", err)
	}

	token := self.client.Publish(batchTopic, 1, false, message)
	token.Wait()
	if err := token.Error(); err != nil {
		return fmt.Errorf("publish poll batch to MQ error: %v", err)
	}

	self.logger.Log(fmt.Sprintf("publish poll batch to MQ ok: %#v", pollBatch))

	return nil
}

func (self *MQService) waitConnection() {
	for {
		if self.client.IsConnected() {
			self.logger.Log("MQTT connected")
			return
		}

		self.logger.Log("waiting for MQTT connection")
		time.Sleep(retryIntervalSec)
	}
}

func (self *MQService) handleActions(handler ActionHandlerFn) mqtt.MessageHandler {
	return func(_ mqtt.Client, message mqtt.Message) {
		var actionRequestRaw map[string]any

		if err := json.Unmarshal(message.Payload(), &actionRequestRaw); err != nil {
			self.logger.Error(fmt.Errorf("cannot decode action: %v", err))
			return
		}

		var actionType models.ActionType

		if valueRaw, has := actionRequestRaw["action"]; !has {
			self.logger.Error(fmt.Errorf("invalid action: %v", actionRequestRaw))
			return
		} else if valueAsString, ok := valueRaw.(string); !ok {
			self.logger.Error(fmt.Errorf("invalid action: %v", actionRequestRaw))
			return
		} else if actionType = models.ActionType(valueAsString); !actionType.IsValid() {
			self.logger.Error(fmt.Errorf("undefined action: %s", actionType))
			return
		}

		var actionRequest models.ActionRequest

		switch actionType {
		case models.ReadActionType:
			actionRequest = &models.ReadActionRequest{}
		}

		json.Unmarshal(message.Payload(), actionRequest)

		self.logger.Log(fmt.Sprintf("recieved action: %#v", actionRequest))

		handler(actionRequest)
	}
}
