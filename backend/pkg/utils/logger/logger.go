package logger

import (
	"fmt"
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

const (
	defaultLogFilePath = "/var/log/alspy.log"
	logFileMode        = 0o644
)

// NewLogger writes JSON logs to LOG_FILE (defaulting to the container path).
// If that file cannot be opened - which is the normal case when running the
// server as an ordinary user during development - it falls back to stderr
// rather than refusing to boot.
func NewLogger() (*zap.Logger, error) {
	path := os.Getenv("LOG_FILE")
	if path == "" {
		path = defaultLogFilePath
	}

	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.TimeKey = "timestamp"
	encoder := zapcore.NewJSONEncoder(encoderConfig)

	writeSyncer, err := openLogFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "logger: falling back to stderr (%v)\n", err)
		writeSyncer = zapcore.Lock(os.Stderr)
	}

	return zap.New(zapcore.NewCore(encoder, writeSyncer, zap.InfoLevel)), nil
}

func openLogFile(path string) (zapcore.WriteSyncer, error) {
	//nolint:gosec // G703/G304: the log path is operator configuration (LOG_FILE), not user input.
	// #nosec G703 G304 -- LOG_FILE is operator configuration, not user input.
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, logFileMode)
	if err != nil {
		return nil, err
	}
	return zapcore.AddSync(file), nil
}
