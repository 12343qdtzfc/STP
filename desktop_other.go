//go:build !windows

package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

func openConsoleWindow(url string) {
	fmt.Println("[STP] 控制台地址:", url)
}

func openPathInOS(path string) {}

func copyClipboard(s string) {}

func runTrayLoop() {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
	<-ch
}
