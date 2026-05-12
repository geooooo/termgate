package termgate_service

import (
	"context"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/geooooo/termgate/internal/config"
	"github.com/geooooo/termgate/internal/logger"
	"github.com/geooooo/termgate/internal/mq_service"
	mq_models "github.com/geooooo/termgate/internal/mq_service/models"
	"github.com/geooooo/termgate/internal/term_sensor_service"
	tss_models "github.com/geooooo/termgate/internal/term_sensor_service/models"
)

type TermgateService struct {
	context           context.Context
	config            *config.Config
	logger            logger.ILogger
	termSensorService term_sensor_service.ITermSensorService
	mqService         mq_service.IMQService
}

func NewTermgateService(
	context context.Context,
	config *config.Config,
	logger logger.ILogger,
	termSensorService term_sensor_service.ITermSensorService,
	mqService mq_service.IMQService,
) *TermgateService {
	return &TermgateService{
		context,
		config,
		logger,
		termSensorService,
		mqService,
	}
}

func (self *TermgateService) Run() {
	self.logger.Log("service is starting")

	if err := self.mqService.Connect(); err != nil {
		self.logger.Error(err)
		os.Exit(1)
	}

	if err := self.mqService.SubscribeToActions(self.handleActions); err != nil {
		self.logger.Error(err)
		os.Exit(1)
	}

	wg := &sync.WaitGroup{}
	wg.Add(1)

	go self.pollSensors(wg)

	self.logger.Log("service started")

	wg.Wait()
}

func (self *TermgateService) Stop() {
	self.logger.Log("service is stoping")

	if err := self.mqService.Close(); err != nil {
		self.logger.Error(err)
	}

	self.logger.Log("service stopped")
}

func (self *TermgateService) pollSensors(wg *sync.WaitGroup) {
	defer wg.Done()

	ticker := time.NewTicker(time.Duration(self.config.PollIntervalSec()) * time.Second)
	defer ticker.Stop()

	self.logger.Log("start sensors polling")

	for {
		select {
		case <-self.context.Done():
			self.logger.Log("stop sensors polling")
			return

		case <-ticker.C:
			self.logger.Log("now sensors polling")

			sensorPollData := self.termSensorService.PollSensors()
			pollBatchItems := make([]mq_models.PollBatchItem, len(sensorPollData))

			for i, sensorPollItem := range sensorPollData {
				var pollBatchItem mq_models.PollBatchItem

				if sensorPollItem.Error != nil {
					pollBatchItem = mq_models.PollBatchItemError{
						SensorID:  sensorPollItem.SensorID,
						Timestamp: sensorPollItem.Timestamp.UnixMilli(),
						Error:     sensorPollItem.Error.Error(),
					}
				} else {
					pollBatchItem = mq_models.PollBatchItemOk{
						SensorID:    sensorPollItem.SensorID,
						Timestamp:   sensorPollItem.Timestamp.UnixMilli(),
						Temperature: sensorPollItem.Temperature,
					}
				}

				pollBatchItems[i] = pollBatchItem
			}

			self.mqService.SendPollBatch(pollBatchItems)
		}
	}
}

func (self *TermgateService) handleActions(actionRequest mq_models.ActionRequest) {
	fmt.Printf("%T\n", actionRequest)
	switch action := actionRequest.(type) {
	case *mq_models.ReadActionRequest:
		self.handleReadAction(*action)
	}
}

func (self *TermgateService) handleReadAction(actionRequest mq_models.ReadActionRequest) {
	response, err := self.termSensorService.ReadSensor(tss_models.SensorReadRequest{
		SensorID: actionRequest.SensorID,
	})

	if err != nil {
		self.logger.Error(err)
		return
	}

	self.mqService.SendAction(mq_models.ReadActionResponse{
		SensorID:    response.SensorID,
		Temperature: response.Temperature,
	})
}
