package utils

type Error struct {
	InternalError error         `json:"internal_error"`
	ExternalError ExternalError `json:"external_error"`
}

type ExternalError struct {
	Id            string `json:"id"`
	Message       string `json:"message"`
	Code          int    `json:"code"`
	TransactionId string `json:"transaction_id"`
}
