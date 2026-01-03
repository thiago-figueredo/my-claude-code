package logger

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"reflect"
	"time"
)

type FileLoggerOptions struct {
	Beautify bool
}

type FileLogger struct {
	FilePath string
	Options *FileLoggerOptions
}

func (l *FileLogger) Info(template string, args ...interface{}) {
	file, err := l.logFile()

	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to write to file: %v\n", err)
		return
	}

	defer file.Close()

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	message := l.formatMessage(template, args...)
	fmt.Fprintf(file, "%s [INFO] %s\n", timestamp, message)
}

func (l *FileLogger) Error(template string, args ...interface{}) {
	file, err := l.logFile()

	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to write to file: %v\n", err)
		return
	}

	defer file.Close()

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	message := l.formatMessage(template, args...)
	fmt.Fprintf(file, "%s [ERROR] %s\n", timestamp, message)
}


func (l *FileLogger) Abort(template string, args ...interface{}) {
	l.Error(template, args...)
	os.Exit(1)
}

func (l *FileLogger) formatMessage(template string, args ...interface{}) string {
	formattedArgs := make([]interface{}, len(args))

	for i, arg := range args {
		if !l.shouldFormatAsJSON(arg) {
			formattedArgs[i] = arg
			continue
		}

		jsonStr, err := l.toJSON(arg)
		if err != nil {
			formattedArgs[i] = fmt.Sprintf("[JSON ERROR: %v]", err)
			continue
		}

		formattedArgs[i] = "\n" + jsonStr
	}

	return fmt.Sprintf(template, formattedArgs...)
}

func (l *FileLogger) shouldFormatAsJSON(arg interface{}) bool {
	if arg == nil {
		return false
	}

	val := reflect.ValueOf(arg)
	kind := val.Kind()

	if isComplexKind(kind) {
		return true
	}

	if kind != reflect.Ptr || val.IsNil() {
		return false
	}

	return isComplexKind(val.Elem().Kind())
}

func isComplexKind(kind reflect.Kind) bool {
	return kind == reflect.Struct ||
		kind == reflect.Map ||
		kind == reflect.Slice ||
		kind == reflect.Array
}

func (l *FileLogger) toJSON(arg interface{}) (string, error) {
	jsonBytes, err := json.MarshalIndent(arg, "  ", "  ")
	if err != nil {
		return "", err
	}
	return string(jsonBytes), nil
}

func (l *FileLogger) logFile() (*os.File, error) {
	dir := path.Dir(l.FilePath)

	if _, err := os.Stat(dir); os.IsNotExist(err) {
		err = os.MkdirAll(dir, 0744)

		if err != nil {
			return nil, err
		}
	}

	file, err := os.OpenFile(l.FilePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}

	return file, nil
}
	
var DefaultFileLogger = &FileLogger{
	FilePath: path.Join("logs", "cli.log"),
	Options: &FileLoggerOptions{Beautify: true},
}
	