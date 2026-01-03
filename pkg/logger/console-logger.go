package logger

import (
	"fmt"
	"os"

	"github.com/davecgh/go-spew/spew"
)

type ConsoleLogger struct {}

func (l *ConsoleLogger) Info(template string, args ...interface{}) {
	spew.Dump("[INFO] %s", template)
	spew.Dump(args)
}

func (l *ConsoleLogger) Error(template string, args ...interface{}) {
	template = "[ERROR] " + template	
	spew.Dump(fmt.Sprintf(template, args...))
}

func (l *ConsoleLogger) Abort(template string, args ...interface{}) {
	l.Error(template, args...)
	os.Exit(1)
}