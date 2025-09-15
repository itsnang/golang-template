package logger

import (
	"sync"

	"go.uber.org/zap"
)

var (
	log  *zap.SugaredLogger
	once sync.Once
)

func Init(isProduction bool) {

	once.Do(func() {
		var baseLogger *zap.Logger
		var err error

		if isProduction {
			baseLogger, err = zap.NewProduction()
		} else {
			baseLogger, err = zap.NewDevelopment()
		}

		if err != nil {
			panic("cannot initialize logger: " + err.Error())
		}

		log = baseLogger.Sugar()

	})
}

func Info(args ...interface{}) {
	log.Info(args...)
}

func Infof(format string, args ...interface{}) {
	log.Infof(format, args...)
}

func Infow(format string, args ...interface{}) {
	log.Infow(format, args...)
}

func Error(args ...interface{}) {
	log.Error(args...)
}

func Errorf(format string, args ...interface{}) {
	log.Errorf(format, args...)
}

func Debug(args ...interface{}) {
	log.Debug(args...)
}

func Debugf(format string, args ...interface{}) {
	log.Debugf(format, args...)
}

func Fatal(args ...interface{}) {
	log.Fatal(args...)
}

func With(fields ...interface{}) *zap.SugaredLogger {
	return log.With(fields...)
}
