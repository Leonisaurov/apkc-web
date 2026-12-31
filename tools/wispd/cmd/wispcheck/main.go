// wispcheck verifica un artefacto Maven inmutable de extremo a extremo con
// el protocolo binario WISP real y la validación TLS normal de Go. No altera
// la configuración del relay ni reintenta una respuesta truncada.
package main

import (
	"bufio"
	"crypto/sha256"
	"crypto/tls"
	"encoding/binary"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"time"

	"github.com/gorilla/websocket"
)

const (
	host    = "repo.maven.apache.org"
	path    = "/maven2/org/jetbrains/kotlin/kotlin-stdlib/1.9.0/kotlin-stdlib-1.9.0.jar"
	wantSHA = "35aeffbe2db5aa446072cee50fcee48b7fa9e2fc51ca37c0cc7d7d0bc39d952e"
	maxBody = 8 << 20
)

func frame(typ byte, id uint32, payload []byte) []byte {
	b := make([]byte, 5+len(payload))
	b[0] = typ
	binary.LittleEndian.PutUint32(b[1:5], id)
	copy(b[5:], payload)
	return b
}

type tunnel struct {
	net.Conn
	ws         *websocket.Conn
	pending    []byte
	credit     uint32
	closed     bool
	dataFrames int
}

func (s *tunnel) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	for len(s.pending) == 0 {
		if s.closed {
			return 0, io.EOF
		}
		kind, b, err := s.ws.ReadMessage()
		if err != nil {
			return 0, err
		}
		if kind != websocket.BinaryMessage {
			return 0, fmt.Errorf("non-binary WISP message")
		}
		for len(b) > 0 {
			if len(b) < 5 || binary.LittleEndian.Uint32(b[1:5]) != 1 {
				return 0, fmt.Errorf("unexpected stream or short WISP packet")
			}
			switch b[0] {
			case 2:
				if s.closed {
					return 0, fmt.Errorf("DATA after CLOSE")
				}
				s.dataFrames++
				s.pending = b[5:]
				b = nil
			case 3:
				if len(b) < 9 || s.closed {
					return 0, fmt.Errorf("invalid CONTINUE")
				}
				s.credit = binary.LittleEndian.Uint32(b[5:9])
				b = b[9:]
			case 4:
				if len(b) < 6 || b[5] != 2 || s.closed {
					return 0, fmt.Errorf("invalid or non-orderly CLOSE: %x", b)
				}
				s.closed = true
				b = b[6:]
			default:
				return 0, fmt.Errorf("unexpected WISP type %d", b[0])
			}
		}
	}
	n := copy(p, s.pending)
	s.pending = s.pending[n:]
	return n, nil
}
func (s *tunnel) Write(p []byte) (int, error) {
	sent := 0
	for len(p) > 0 {
		if s.closed || s.credit == 0 {
			return sent, fmt.Errorf("WISP stream closed or credit exhausted")
		}
		n := min(len(p), 16<<10)
		if err := s.ws.WriteMessage(websocket.BinaryMessage, frame(2, 1, p[:n])); err != nil {
			return sent, err
		}
		s.credit--
		sent += n
		p = p[n:]
	}
	return sent, nil
}
func (s *tunnel) Close() error { return s.ws.Close() }
func (s *tunnel) SetDeadline(t time.Time) error {
	if err := s.ws.SetReadDeadline(t); err != nil {
		return err
	}
	return s.ws.SetWriteDeadline(t)
}
func (s *tunnel) SetReadDeadline(t time.Time) error  { return s.ws.SetReadDeadline(t) }
func (s *tunnel) SetWriteDeadline(t time.Time) error { return s.ws.SetWriteDeadline(t) }

func dial(relay, origin string) (*websocket.Conn, *http.Response, error) {
	h := http.Header{}
	h.Set("Origin", origin)
	d := websocket.Dialer{HandshakeTimeout: 10 * time.Second, Proxy: http.ProxyFromEnvironment,
		TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12}}
	return d.Dial(relay, h)
}

func check(relay, origin string) error {
	u, err := url.Parse(relay)
	if err != nil || u.Hostname() == "" || u.User != nil || u.Fragment != "" || u.RawQuery != "" ||
		(u.Path != "/wisp/" && u.Path != "/wisp-general/") {
		return fmt.Errorf("invalid relay URL")
	}
	// WebSocket sin TLS solo se permite para el relay local en loopback.
	// El TLS hacia el artefacto siempre se valida.
	ip := net.ParseIP(u.Hostname())
	if u.Scheme != "wss" && !(u.Scheme == "ws" && ip != nil && ip.IsLoopback()) {
		return fmt.Errorf("relay requires WSS (except loopback)")
	}
	denied, resp, err := dial(relay, "https://denied.invalid")
	if denied != nil {
		_ = denied.Close()
	}
	if resp != nil && resp.Body != nil {
		defer resp.Body.Close()
	}
	if err == nil || resp == nil || resp.StatusCode != http.StatusForbidden {
		return fmt.Errorf("denied Origin did not return 403: %v", err)
	}
	fmt.Println("DENIED_ORIGIN=403")

	ws, resp, err := dial(relay, origin)
	if err != nil {
		return fmt.Errorf("authorized handshake: %w", err)
	}
	defer ws.Close()
	if resp.StatusCode != http.StatusSwitchingProtocols {
		return fmt.Errorf("unexpected authorized status %d", resp.StatusCode)
	}
	fmt.Println("AUTHORIZED_ORIGIN=101")
	_ = ws.SetReadDeadline(time.Now().Add(30 * time.Second))
	_ = ws.SetWriteDeadline(time.Now().Add(30 * time.Second))
	kind, initial, err := ws.ReadMessage()
	if err != nil || kind != websocket.BinaryMessage || len(initial) != 9 || initial[0] != 3 ||
		binary.LittleEndian.Uint32(initial[1:5]) != 0 {
		return fmt.Errorf("invalid initial CONTINUE: %v", err)
	}
	credit := binary.LittleEndian.Uint32(initial[5:9])
	if credit == 0 {
		return fmt.Errorf("zero credit")
	}
	if err := ws.WriteMessage(websocket.BinaryMessage, frame(1, 1, append([]byte{1, 0xbb, 0x01}, host...))); err != nil {
		return err
	}
	conn := &tunnel{Conn: ws.UnderlyingConn(), ws: ws, credit: credit}
	secure := tls.Client(conn, &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12})
	if err := secure.Handshake(); err != nil {
		return fmt.Errorf("upstream TLS: %w", err)
	}
	if _, err := io.WriteString(secure, "GET "+path+" HTTP/1.1\r\nHost: "+host+"\r\nConnection: close\r\nAccept-Encoding: identity\r\n\r\n"); err != nil {
		return err
	}
	br := bufio.NewReader(secure)
	r, err := http.ReadResponse(br, nil)
	if err != nil {
		return fmt.Errorf("HTTPS headers: %w", err)
	}
	defer r.Body.Close()
	b, err := io.ReadAll(io.LimitReader(r.Body, maxBody+1))
	if err != nil {
		return fmt.Errorf("incomplete HTTPS body: %w", err)
	}
	if len(b) > maxBody || r.StatusCode != 200 || (r.ContentLength >= 0 && r.ContentLength != int64(len(b))) ||
		fmt.Sprintf("%x", sha256.Sum256(b)) != wantSHA {
		return fmt.Errorf("unexpected HTTPS artifact status=%d length=%d expected_length=%d sha256=%x", r.StatusCode, len(b), r.ContentLength, sha256.Sum256(b))
	}
	extra, err := io.Copy(io.Discard, br)
	if err != nil || extra != 0 {
		return fmt.Errorf("TLS termination: extra=%d err=%v", extra, err)
	}
	extra, err = io.Copy(io.Discard, conn)
	if err != nil || extra != 0 || !conn.closed {
		return fmt.Errorf("WISP termination: extra=%d closed=%v err=%v", extra, conn.closed, err)
	}
	fmt.Printf("HTTPS_STATUS=%d BYTES=%d SHA256=%x DATA_FRAMES=%d CLOSE=02 TLS_verified=true\n", r.StatusCode, len(b), sha256.Sum256(b), conn.dataFrames)
	return nil
}
func main() {
	relay := flag.String("relay", "wss://wisp.dolci-vita.link/wisp/", "relay URL (WSS or local loopback WS)")
	origin := flag.String("origin", "https://apkc-studio.surge.sh", "existing authorized Origin")
	flag.Parse()
	if err := check(*relay, *origin); err != nil {
		log.Fatal(err)
	}
}
