package models

import "slices"

type ActionType string

const (
	ReadActionType = ActionType("read")
)

var actionTypes = []ActionType{
	ReadActionType,
}

func (self *ActionType) IsValid() bool {
	return slices.Contains(actionTypes, *self)
}
