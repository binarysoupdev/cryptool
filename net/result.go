package net

import (
	"fmt"
)

const (
	RESULT_OK    = 0
	RESULT_ERROR = 1
)

func (c Conn) SendResultOK() error {
	return c.WriteMessage([]byte{RESULT_OK})
}

func (c Conn) SendResultError(err error) error {
	if err := c.WriteMessage([]byte{RESULT_ERROR}); err != nil {
		return err
	}
	return c.WriteMessage([]byte(err.Error()))
}

func (c Conn) CheckResult() error {
	status, err := c.ReadMessage()
	if err != nil {
		return err
	}

	switch status[0] {
	case RESULT_OK:
		return nil
	case RESULT_ERROR:
		msg, err := c.ReadMessage()
		if err != nil {
			return err
		}
		return fmt.Errorf("conn: %s", msg)
	default:
		return fmt.Errorf("invalid status: %d", status[0])
	}
}
