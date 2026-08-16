package utils

import "go.uber.org/zap"

var Logger *zap.Logger

// LogInit
// Initiates a Zap logger instance
func LogInit() {
	l, err := zap.NewProduction()
	if err != nil {
		panic(err)
	}
	Logger = l
}

// WriteErrorLog
// Handles writing an error log with the appropriate fields
func WriteErrorLog(err *Error) {
	Logger.Error(err.ExternalError.Message,
		zap.Error(err.InternalError),
		zap.String("id", err.ExternalError.Id),
		zap.String("message", err.ExternalError.Message),
		zap.Int("code", err.ExternalError.Code),
		zap.String("transactionId", err.ExternalError.TransactionId),
	)
}

// GenerateError
// Generates an error when processing API articles
func GenerateError(id, message string, code int, transactionId string, err error) *Error {
	return &Error{
		InternalError: err,
		ExternalError: ExternalError{
			Id:            id,
			Message:       message,
			Code:          code,
			TransactionId: transactionId,
		},
	}
}
