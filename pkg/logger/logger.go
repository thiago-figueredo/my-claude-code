package logger

type Logger interface {
	Info(template string, args ...interface{})
	Error(template string, args ...interface{})
	Abort(template string, args ...interface{})
}
