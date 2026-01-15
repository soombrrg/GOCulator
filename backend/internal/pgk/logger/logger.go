package logger

import (
	"io"
	"os"
	"sync"

	"github.com/sirupsen/logrus"
	"gopkg.in/natefinch/lumberjack.v2"
)

var instance *logrus.Logger
var once sync.Once

func Init() *logrus.Logger {
	once.Do(func() {
		instance = logrus.New()
		setupLogger(instance)
	})
	return instance
}

func Get() *logrus.Logger {
	if instance == nil {
		instance = Init()
	}
	return instance
}

func setupLogger(logger *logrus.Logger) {
	fileWriter := &lumberjack.Logger{
		Filename: "log/main.log",
		MaxSize:  50,   // megabytes
		Compress: true, // disabled by default
	}
	mw := io.MultiWriter(os.Stdout, fileWriter)

	logger.SetOutput(mw)
}
