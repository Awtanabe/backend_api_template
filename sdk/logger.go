package sdk

import (
	"os"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/pkgerrors"
)

var log Logger

type Logger interface {
	Info(message string)
	Error(err error)
}

type logger struct {
	logger zerolog.Logger
}

func SetUpLogger() {
	// pkg/errorsのstack traceを自動で処理
	zerolog.ErrorStackMarshaler = pkgerrors.MarshalStack
	log = &logger{
		logger: zerolog.New(os.Stderr).With().Timestamp().Logger(),
	}
}

func GetLogger() Logger {
	return log
}

func (l *logger) Info(message string) {
	l.logger.Info().Msg(message)
}

func (l *logger) Error(err error) {
	l.logger.Error().Stack().Err(err).Msg("")
}
