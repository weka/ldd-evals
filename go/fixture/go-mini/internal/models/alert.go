package models

import (
	"errors"
	"net/url"
)

type Alert struct {
	Channel   string
	Recipient string
	Summary   string
}

// DeliveryTimedOut reports whether a delivery failed only because the receiver
// did not answer in time. Such an alert is worth another try.
func DeliveryTimedOut(err error) bool {
	var ue *url.Error
	if !errors.As(err, &ue) {
		return false
	}
	return ue.Timeout()
}
