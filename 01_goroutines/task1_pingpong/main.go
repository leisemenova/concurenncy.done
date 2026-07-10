package main

import (
	"fmt"
	"io"
	"os"
	"sync"
)

// PingPong должен запускать две горутины "ping" и "pong",
// которые поочередно выводят строки пять раз каждая.
// Реализуйте синхронизацию через каналы и ожидание завершения.
func PingPong(w io.Writer) {
	var wg sync.WaitGroup
	pingChan := make(chan struct{})
	pongChan := make(chan struct{})
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 5; i++ {
			<-pingChan
			fmt.Fprintln(w, "ping")
			pongChan <- struct{}{}
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 5; i++ {
			<-pongChan
			fmt.Fprintln(w, "pong")
			if i < 4 {
				pingChan <- struct{}{}
			}
		}
	}()
	pingChan <- struct{}{}
	wg.Wait()

	// TODO: реализовать обмен сообщениями между горутинами
}

func main() {
	PingPong(os.Stdout)
}
