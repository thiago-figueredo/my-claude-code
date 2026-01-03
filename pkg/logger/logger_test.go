package logger

import (
	"os"
	"path"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestFileLogger tests the FileLogger implementation
func TestFileLogger_Info(t *testing.T) {
	tmpDir := t.TempDir()
	logFile := path.Join(tmpDir, "test.log")

	logger := &FileLogger{
		FilePath: logFile,
		Options:  &FileLoggerOptions{Beautify: true},
	}

	logger.Info("Test message: %s", "hello")

	content, err := os.ReadFile(logFile)
	assert.NoError(t, err)
	assert.Contains(t, string(content), "[INFO]")
	assert.Contains(t, string(content), "Test message: hello")
}

func TestFileLogger_Error(t *testing.T) {
	tmpDir := t.TempDir()
	logFile := path.Join(tmpDir, "test.log")

	logger := &FileLogger{
		FilePath: logFile,
		Options:  &FileLoggerOptions{Beautify: true},
	}

	logger.Error("Error message: %s", "something went wrong")

	content, err := os.ReadFile(logFile)
	assert.NoError(t, err)
	assert.Contains(t, string(content), "[ERROR]")
	assert.Contains(t, string(content), "Error message: something went wrong")
}

func TestFileLogger_Info_CreatesDirectory(t *testing.T) {
	tmpDir := t.TempDir()
	logFile := path.Join(tmpDir, "subdir", "test.log")

	logger := &FileLogger{
		FilePath: logFile,
		Options:  &FileLoggerOptions{Beautify: true},
	}

	logger.Info("Test message")

	assert.FileExists(t, logFile)
}

func TestFileLogger_Info_AppendsToFile(t *testing.T) {
	tmpDir := t.TempDir()
	logFile := path.Join(tmpDir, "test.log")

	logger := &FileLogger{
		FilePath: logFile,
		Options:  &FileLoggerOptions{Beautify: true},
	}

	logger.Info("First message")
	logger.Info("Second message")

	content, err := os.ReadFile(logFile)
	assert.NoError(t, err)
	assert.Contains(t, string(content), "First message")
	assert.Contains(t, string(content), "Second message")
}

func TestFileLogger_FormatMessage_SimpleString(t *testing.T) {
	logger := &FileLogger{
		Options: &FileLoggerOptions{Beautify: true},
	}

	result := logger.formatMessage("Hello %s", "world")

	assert.Equal(t, "Hello world", result)
}

func TestFileLogger_FormatMessage_WithStruct(t *testing.T) {
	logger := &FileLogger{
		Options: &FileLoggerOptions{Beautify: true},
	}

	data := struct {
		Name string `json:"name"`
	}{Name: "test"}

	result := logger.formatMessage("Data: %v", data)

	assert.Contains(t, result, "name")
	assert.Contains(t, result, "test")
}

func TestFileLogger_FormatMessage_WithMap(t *testing.T) {
	logger := &FileLogger{
		Options: &FileLoggerOptions{Beautify: true},
	}

	data := map[string]string{"key": "value"}

	result := logger.formatMessage("Data: %v", data)

	assert.Contains(t, result, "key")
	assert.Contains(t, result, "value")
}

func TestFileLogger_FormatMessage_WithSlice(t *testing.T) {
	logger := &FileLogger{
		Options: &FileLoggerOptions{Beautify: true},
	}

	data := []string{"a", "b", "c"}

	result := logger.formatMessage("Data: %v", data)

	assert.Contains(t, result, "a")
	assert.Contains(t, result, "b")
	assert.Contains(t, result, "c")
}

func TestFileLogger_ShouldFormatAsJSON_Nil(t *testing.T) {
	logger := &FileLogger{}

	assert.False(t, logger.shouldFormatAsJSON(nil))
}

func TestFileLogger_ShouldFormatAsJSON_String(t *testing.T) {
	logger := &FileLogger{}

	assert.False(t, logger.shouldFormatAsJSON("hello"))
}

func TestFileLogger_ShouldFormatAsJSON_Int(t *testing.T) {
	logger := &FileLogger{}

	assert.False(t, logger.shouldFormatAsJSON(42))
}

func TestFileLogger_ShouldFormatAsJSON_Struct(t *testing.T) {
	logger := &FileLogger{}

	data := struct{ Name string }{Name: "test"}

	assert.True(t, logger.shouldFormatAsJSON(data))
}

func TestFileLogger_ShouldFormatAsJSON_Map(t *testing.T) {
	logger := &FileLogger{}

	assert.True(t, logger.shouldFormatAsJSON(map[string]int{}))
}

func TestFileLogger_ShouldFormatAsJSON_Slice(t *testing.T) {
	logger := &FileLogger{}

	assert.True(t, logger.shouldFormatAsJSON([]string{}))
}

func TestFileLogger_ShouldFormatAsJSON_PointerToStruct(t *testing.T) {
	logger := &FileLogger{}

	data := &struct{ Name string }{Name: "test"}

	assert.True(t, logger.shouldFormatAsJSON(data))
}

func TestFileLogger_ShouldFormatAsJSON_NilPointer(t *testing.T) {
	logger := &FileLogger{}

	var ptr *struct{ Name string }

	assert.False(t, logger.shouldFormatAsJSON(ptr))
}

func TestFileLogger_ToJSON_Success(t *testing.T) {
	logger := &FileLogger{}

	data := map[string]string{"key": "value"}
	result, err := logger.toJSON(data)

	assert.NoError(t, err)
	assert.Contains(t, result, "key")
	assert.Contains(t, result, "value")
}

func TestFileLogger_LogFile_InvalidPath(t *testing.T) {
	logger := &FileLogger{
		FilePath: "/nonexistent/deeply/nested/path/that/should/fail/test.log",
	}

	// This should fail because we can't create directories in root
	logger.Info("test")
	// No assertion needed - just verifying it doesn't panic
}

// TestDefaultFileLogger tests the default logger instance
func TestDefaultFileLogger_NotNil(t *testing.T) {
	assert.NotNil(t, DefaultFileLogger)
	assert.NotEmpty(t, DefaultFileLogger.FilePath)
	assert.NotNil(t, DefaultFileLogger.Options)
}

func TestDefaultFileLogger_PathContainsLogs(t *testing.T) {
	assert.True(t, strings.Contains(DefaultFileLogger.FilePath, "logs"))
}

// TestFileLogger_Error_FailedLogFile tests Error when log file creation fails
func TestFileLogger_Error_FailedLogFile(t *testing.T) {
	logger := &FileLogger{
		FilePath: "/nonexistent/deeply/nested/path/that/should/fail/test.log",
		Options:  &FileLoggerOptions{Beautify: true},
	}

	// Should not panic, just print to stderr
	logger.Error("test error: %s", "message")
}

// TestFileLogger_LogFile_OpenFileError tests logFile when os.OpenFile fails
func TestFileLogger_LogFile_OpenFileError(t *testing.T) {
	// Create a directory where the log file should be
	tmpDir := t.TempDir()
	logFilePath := path.Join(tmpDir, "test.log")

	// Create a directory with the same name as the log file to cause OpenFile to fail
	err := os.Mkdir(logFilePath, 0755)
	assert.NoError(t, err)

	logger := &FileLogger{
		FilePath: logFilePath,
		Options:  &FileLoggerOptions{Beautify: true},
	}

	// Should not panic, just return error
	logger.Info("test message")
}

// TestConsoleLogger tests the ConsoleLogger implementation
func TestConsoleLogger_Info(t *testing.T) {
	logger := &ConsoleLogger{}

	// Just verify it doesn't panic
	logger.Info("Test message: %s", "hello")
}

func TestConsoleLogger_Error(t *testing.T) {
	logger := &ConsoleLogger{}

	// Just verify it doesn't panic
	logger.Error("Error message: %s", "something went wrong")
}

// TestLoggerInterface ensures both loggers implement the interface
func TestLoggerInterface_FileLogger(t *testing.T) {
	var _ Logger = &FileLogger{}
}

func TestLoggerInterface_ConsoleLogger(t *testing.T) {
	var _ Logger = &ConsoleLogger{}
}

// TestFileLogger_Error_WriteSuccess tests Error with successful write
func TestFileLogger_Error_WriteSuccess(t *testing.T) {
	tmpDir := t.TempDir()
	logFile := path.Join(tmpDir, "test.log")

	logger := &FileLogger{
		FilePath: logFile,
		Options:  &FileLoggerOptions{Beautify: true},
	}

	logger.Error("Error: %d", 42)

	content, err := os.ReadFile(logFile)
	assert.NoError(t, err)
	assert.Contains(t, string(content), "Error: 42")
}

// TestFileLogger_FormatMessage_JSONError tests formatMessage with JSON error
func TestFileLogger_FormatMessage_JSONError(t *testing.T) {
	logger := &FileLogger{
		Options: &FileLoggerOptions{Beautify: true},
	}

	// Create a struct with a channel field that can't be marshaled to JSON
	type BadStruct struct {
		Ch chan int
	}
	bad := BadStruct{Ch: make(chan int)}

	result := logger.formatMessage("Data: %v", bad)

	assert.Contains(t, result, "JSON ERROR")
}

// TestFileLogger_ShouldFormatAsJSON_PointerToMap tests pointer to map
func TestFileLogger_ShouldFormatAsJSON_PointerToMap(t *testing.T) {
	logger := &FileLogger{}

	m := map[string]int{"a": 1}
	assert.True(t, logger.shouldFormatAsJSON(&m))
}

// TestFileLogger_ShouldFormatAsJSON_PointerToSlice tests pointer to slice
func TestFileLogger_ShouldFormatAsJSON_PointerToSlice(t *testing.T) {
	logger := &FileLogger{}

	s := []string{"a", "b"}
	assert.True(t, logger.shouldFormatAsJSON(&s))
}

// TestFileLogger_ShouldFormatAsJSON_Array tests array type
func TestFileLogger_ShouldFormatAsJSON_Array(t *testing.T) {
	logger := &FileLogger{}

	arr := [3]int{1, 2, 3}
	assert.True(t, logger.shouldFormatAsJSON(arr))
}

// TestFileLogger_ShouldFormatAsJSON_PointerToArray tests pointer to array
func TestFileLogger_ShouldFormatAsJSON_PointerToArray(t *testing.T) {
	logger := &FileLogger{}

	arr := [3]int{1, 2, 3}
	assert.True(t, logger.shouldFormatAsJSON(&arr))
}

// TestFileLogger_LogFile_DirectoryCreation tests directory creation
func TestFileLogger_LogFile_DirectoryCreation(t *testing.T) {
	tmpDir := t.TempDir()
	logFile := path.Join(tmpDir, "new", "nested", "dir", "test.log")

	logger := &FileLogger{
		FilePath: logFile,
		Options:  &FileLoggerOptions{Beautify: true},
	}

	logger.Info("Test message")

	assert.FileExists(t, logFile)
}
