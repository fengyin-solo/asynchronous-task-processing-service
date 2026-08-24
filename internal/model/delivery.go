package model

const (
	DeliveryPending = "pending"
	DeliverySent    = "sent"
)

type DeliveryResult struct {
	TaskID string
	State  string
}
