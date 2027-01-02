package main

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestGuestTerminalSnapshots(t *testing.T) {
	m := &model{Ejecucion: &execution{Terminales: []json.RawMessage{json.RawMessage(`{"fd":64,"pid":1000,"rows":24,"columns":80,"running":true,"connected":true,"outputBase64":"G1szMW1vaw0K"}`), json.RawMessage(`{"fd":-1,"pid":0}`)}}}
	ts := terminalSnapshots(m)
	if len(ts) != 1 || ts[0].FD != 64 || ts[0].PID != 1000 || ts[0].Rows != 24 || !bytes.Equal(terminalBytes(ts[0]), []byte("\x1b[31mok\r\n")) {
		t.Fatal(ts)
	}
	a := &frontend{model: m}
	if !a.terminalConnected(64, 1000) || a.terminalConnected(64, 999) {
		t.Fatal("PTY identity")
	}
}
