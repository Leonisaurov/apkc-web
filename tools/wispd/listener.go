package main

import (
	"net"
	"sync"
)

// El límite de sesión WISP solo se aplica después de HTTP/TLS. Limitar también
// los sockets aceptados evita que conexiones a medio handshake consuman un
// número ilimitado de descriptores, buffers y goroutines del servidor.
const maxSocketsHTTP = 64

type listenerLimitado struct {
	net.Listener
	huecos  chan struct{}
	cerrado chan struct{}
	unaVez  sync.Once
	err     error
}

func limitarListener(ln net.Listener, maxSockets int) *listenerLimitado {
	return &listenerLimitado{Listener: ln, huecos: make(chan struct{}, maxSockets), cerrado: make(chan struct{})}
}

func (l *listenerLimitado) Accept() (net.Conn, error) {
	select {
	case <-l.cerrado:
		return nil, net.ErrClosed
	case l.huecos <- struct{}{}:
	}
	conn, err := l.Listener.Accept()
	if err != nil {
		<-l.huecos
		return nil, err
	}
	return &connLimitada{Conn: conn, liberar: func() { <-l.huecos }}, nil
}

func (l *listenerLimitado) Close() error {
	l.unaVez.Do(func() {
		close(l.cerrado)
		l.err = l.Listener.Close()
	})
	return l.err
}

type connLimitada struct {
	net.Conn
	liberar func()
	unaVez  sync.Once
	err     error
}

func (c *connLimitada) Close() error {
	c.unaVez.Do(func() {
		defer c.liberar()
		c.err = c.Conn.Close()
	})
	return c.err
}
