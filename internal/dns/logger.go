package dns

import (
	"log"
	"os"
	"strings"
)

var logLevel string

func init() {
	logLevel = strings.ToLower(os.Getenv("LOG_LEVEL"))
	if logLevel == "" {
		logLevel = "quiet" // デフォルトは簡潔モード
	}
}

// logInfo は常に表示される情報ログ（クエリと結果）
func logInfo(format string, v ...interface{}) {
	log.Printf(format, v...)
}

// logDebug は詳細ログ（verboseモードでのみ表示）
func logDebug(format string, v ...interface{}) {
	if logLevel == "verbose" {
		log.Printf(format, v...)
	}
}

// IsVerbose returns true if verbose logging is enabled
func IsVerbose() bool {
	return logLevel == "verbose"
}
