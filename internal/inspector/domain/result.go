package inspector

import (
	"fmt"
	"time"
)

type ResultStatus string

type ExtraInfoVisitor any
type ResultExtraInfo interface {
	Accept(ExtraInfoVisitor, Result) error
}

var ErrVisitorNotFound = fmt.Errorf("visitor not found")

const (
	ResultStatusSuccess ResultStatus = "success"
	ResultStatusError   ResultStatus = "error"
)

type Result struct {
	Status ResultStatus
	Start  time.Time
	End    time.Time
	Extra  ResultExtraInfo
}
