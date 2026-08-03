package main

import (
	"log"
	"os"
	"path/filepath"
)

// logger 默认输出到 stderr；initLogging 后改为输出到 %TEMP%/mlite.log。
var logger = log.New(os.Stderr, "[mlite] ", log.LstdFlags)

func initLogging() {
	path := filepath.Join(os.TempDir(), "mlite.log")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return // 保持 stderr 输出
	}
	logger = log.New(f, "[mlite] ", log.LstdFlags)
	logger.Println("日志文件: " + path)
}
