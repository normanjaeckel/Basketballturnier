package sse

import (
	"sync"
)

type Broker struct {
	mu          sync.Mutex
	clients     map[chan string]bool
	addListener chan chan string
	removeListener chan chan string
	notifier    chan string
}

func NewBroker() *Broker {
	b := &Broker{
		clients:        make(map[chan string]bool),
		addListener:    make(chan chan string),
		removeListener: make(chan chan string),
		notifier:       make(chan string),
	}
	go b.listen()
	return b
}

func (b *Broker) listen() {
	for {
		select {
		case ch := <-b.addListener:
			b.mu.Lock()
			b.clients[ch] = true
			b.mu.Unlock()
		case ch := <-b.removeListener:
			b.mu.Lock()
			delete(b.clients, ch)
			close(ch)
			b.mu.Unlock()
		case event := <-b.notifier:
			b.mu.Lock()
			for ch := range b.clients {
				select {
				case ch <- event:
				default:
				}
			}
			b.mu.Unlock()
		}
	}
}

func (b *Broker) Subscribe() chan string {
	ch := make(chan string, 10)
	b.addListener <- ch
	return ch
}

func (b *Broker) Unsubscribe(ch chan string) {
	b.removeListener <- ch
}

func (b *Broker) Broadcast(msg string) {
	b.notifier <- msg
}
