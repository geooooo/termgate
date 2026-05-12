package mq_service

import "github.com/geooooo/termgate/internal/mq_service/models"

type ActionHandlerFn func(models.ActionRequest)

type IMQService interface {
	Connect() error
	Close() error
	SubscribeToActions(ActionHandlerFn) error
	SendAction(action models.ActionResponse) error
	SendPollBatch(pollBatch []models.PollBatchItem) error
}
