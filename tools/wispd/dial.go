package main

import (
	"context"
	"net"
	"sync"
	"time"
)

const retrasoFamiliaAlterna = 300 * time.Millisecond

// dialSerie reparte el plazo que queda entre las direcciones numéricas de
// una familia, sin repetir DNS. Una primera IP silenciosa no puede gastar
// todo el plazo si quedan otras. El mínimo de 2 s sigue la política de Go.
func (s *servidor) dialSerie(ctx context.Context, red string, dirs []string) (net.Conn, error) {
	var ultimo error = net.ErrClosed
	for i, dir := range dirs {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		intento := ctx
		cancel := func() {}
		if fin, ok := ctx.Deadline(); ok && len(dirs)-i > 1 {
			resta := time.Until(fin)
			cupo := max(resta/time.Duration(len(dirs)-i), 2*time.Second)
			if cupo < resta {
				intento, cancel = context.WithTimeout(ctx, cupo)
			}
		}
		conn, err := s.dial(intento, red, dir)
		cancel()
		if err == nil && conn != nil && ctx.Err() == nil {
			return conn, nil
		}
		if conn != nil {
			_ = conn.Close()
		}
		if err == nil {
			err = net.ErrClosed
		}
		ultimo = err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return nil, ultimo
}

func familiaIPv4(dir string) bool {
	host, _, err := net.SplitHostPort(dir)
	return err == nil && net.ParseIP(host).To4() != nil
}

// dialValidado solo recibe direcciones que resolverDestino ya comprobó todas.
// TCP prueba la familia alternativa a los 300 ms o al fallo de la preferida,
// con a lo sumo dos diales en curso. El ganador cancela y recoge al perdedor,
// incluidos los sockets que conecten casi simultáneamente. UDP es serial.
func (s *servidor) dialValidado(ctx context.Context, red string, dirs []string) (net.Conn, error) {
	if red != "tcp" || len(dirs) < 2 {
		return s.dialSerie(ctx, red, dirs)
	}
	v4Primera := familiaIPv4(dirs[0])
	var primaria, alterna []string
	for _, dir := range dirs {
		if familiaIPv4(dir) == v4Primera {
			primaria = append(primaria, dir)
		} else {
			alterna = append(alterna, dir)
		}
	}
	if len(alterna) == 0 {
		return s.dialSerie(ctx, red, primaria)
	}

	ctx, cancel := context.WithCancel(ctx)
	var wg sync.WaitGroup
	defer func() { cancel(); wg.Wait() }()
	type resultadoDial struct {
		conn net.Conn
		err  error
	}
	resultados := make(chan resultadoDial)
	lanzar := func(dirs []string) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			conn, err := s.dialSerie(ctx, red, dirs)
			select {
			case resultados <- resultadoDial{conn, err}:
			case <-ctx.Done():
				if conn != nil {
					_ = conn.Close()
				}
			}
		}()
	}
	lanzar(primaria)
	timer := time.NewTimer(retrasoFamiliaAlterna)
	defer timer.Stop()
	pendientes, inicioAlterna := 1, false
	var ultimo error = net.ErrClosed
	activarAlterna := func() {
		if !inicioAlterna {
			inicioAlterna = true
			pendientes++
			timer.Stop()
			lanzar(alterna)
		}
	}
	for pendientes > 0 {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-timer.C:
			activarAlterna()
		case r := <-resultados:
			pendientes--
			if r.conn != nil {
				if err := ctx.Err(); err != nil {
					_ = r.conn.Close()
					return nil, err
				}
				return r.conn, nil
			}
			ultimo = r.err
			activarAlterna()
		}
	}
	return nil, ultimo
}
