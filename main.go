package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/atotto/clipboard"
)

const FilePermUserReadWrite = 0644

func write(path string, text string) error {
	if text == "" {
		return nil
	}
	if len(strings.TrimSpace(path)) < 1 {
		return nil
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, FilePermUserReadWrite)
	if err != nil {
		return err
	}
	defer f.Close()
	line := text + "\n"
	if _, err := f.WriteString(line); err != nil {
		return err
	}
	return nil
}

func watch(out string) {
	fmt.Println("Started clipboard watching. (Stop with Ctrl+C)\n---")

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	last, err := clipboard.ReadAll()
	if err != nil {
		last = ""
	}

	for {
		select {
		case <-ctx.Done():
			fmt.Println("---\nFinished watching.")
			return
		default:
			text, err := clipboard.ReadAll()
			if err == nil && text != last {
				last = text
				fmt.Printf("[%s] Clipboard updated: %s\n", time.Now().Format("15:04:05"), text)
				if err := write(out, text); err != nil {
					fmt.Println(err)
				}
				time.Sleep(500 * time.Millisecond)
			}
		}
	}
}

func main() {
	var (
		out string
	)
	flag.StringVar(&out, "out", "", "output file path.")
	flag.Parse()
	watch(out)
}
