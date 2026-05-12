package logger

import (
	"log"
	"os"
)

type logger struct {
	internalLogger *log.Logger
}

func NewLogger() *logger {
	return &logger{
		internalLogger: log.New(os.Stdout, "", log.LstdFlags),
	}
}

func (self *logger) Log(message string) {
	self.internalLogger.Printf("[INFO] %s\n", message)
}

func (self *logger) Error(err error) {
	self.internalLogger.Printf("[ERROR] %s\n", err.Error())
}
