// GTK/VTE presents only bytes published by the guest PTY. No local shell,
// vte_pty_new, or host subprocess is ever attached to this terminal.
package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
)

type terminalSnapshot struct {
	FD, PID                         int
	Rows, Columns, XPixels, YPixels int
	Running, Connected              bool
	Output, OutputBase64            string
}
type terminalPanel struct {
	window, view, status widget
	fd, pid              int
	epoch                uint64
	output               []byte
	lastSize             string
	lastResize           time.Time
}

var terminalNew func() widget
var terminalFeed func(widget, *byte, int64)
var terminalReset func(widget, int32, int32)
var terminalInput func(widget, int32)
var terminalRows, terminalCols, terminalCharW, terminalCharH func(widget) int64
var terminalCommit uintptr
var terminalOwners = map[widget]*frontend{}

func loadTerminal() error {
	if terminalNew != nil {
		return nil
	}
	h, e := purego.Dlopen("libvte-2.91.so.0", purego.RTLD_NOW|purego.RTLD_LOCAL)
	if e != nil {
		return fmt.Errorf("instala libvte-2.91 para la terminal nativa: %w", e)
	}
	for name, target := range map[string]any{
		"vte_terminal_new": &terminalNew, "vte_terminal_feed": &terminalFeed,
		"vte_terminal_reset": &terminalReset, "vte_terminal_set_input_enabled": &terminalInput,
		"vte_terminal_get_row_count": &terminalRows, "vte_terminal_get_column_count": &terminalCols,
		"vte_terminal_get_char_width": &terminalCharW, "vte_terminal_get_char_height": &terminalCharH,
	} {
		purego.RegisterLibFunc(target, h, name)
	}
	terminalCommit = purego.NewCallback(func(w uintptr, data *byte, count uint32, unused uintptr) {
		a := terminalOwners[w]
		if a == nil || data == nil || count == 0 || count > 65536 {
			return
		}
		b := append([]byte(nil), unsafe.Slice(data, int(count))...)
		p := a.terminal
		if p == nil {
			return
		}
		epoch, fd, pid := p.epoch, p.fd, p.pid
		later(func() {
			if a.epoch != epoch || a.terminal != p || p.fd != fd || p.pid != pid || !a.terminalConnected(fd, pid) {
				return
			}
			a.event([]string{"--pty-escribir", fmt.Sprintf("%d:%d:%s", fd, pid, base64.StdEncoding.EncodeToString(b))}, "", -1)
		})
	})
	return nil
}

func terminalSnapshots(m *model) []terminalSnapshot {
	var out []terminalSnapshot
	if m == nil || m.Ejecucion == nil {
		return out
	}
	for _, raw := range m.Ejecucion.Terminales {
		var t terminalSnapshot
		if json.Unmarshal(raw, &t) == nil && t.FD >= 0 && t.PID > 0 && len(t.OutputBase64) <= 2<<20 && len(t.Output) <= 1<<20 {
			out = append(out, t)
		}
	}
	return out
}
func terminalBytes(t terminalSnapshot) []byte {
	if t.OutputBase64 != "" {
		b, e := base64.StdEncoding.DecodeString(t.OutputBase64)
		if e == nil {
			return b
		}
		return nil
	}
	return []byte(t.Output)
}

// A live PTY is itself driven by the shared input/resize events. Studio does
// not pump arbitrary Runnable queues during its interactive terminal route.
// Pumping unrelated guest Handler tasks here can close an otherwise live FD.
func hasLivePTY(m *model) bool {
	for _, t := range terminalSnapshots(m) {
		if t.Running && t.Connected {
			return true
		}
	}
	return false
}
func (a *frontend) terminalConnected(fd, pid int) bool {
	for _, t := range terminalSnapshots(a.model) {
		if t.FD == fd && t.PID == pid && t.Connected && t.Running {
			return true
		}
	}
	return false
}
func (a *frontend) openTerminal() {
	if a.terminal != nil {
		windowPresent(a.terminal.window)
		return
	}
	if e := loadTerminal(); e != nil {
		a.err(e)
		return
	}
	w := windowNew(0)
	p := &terminalPanel{window: w, view: terminalNew(), status: label("Sin PTY guest"), fd: -1, epoch: a.epoch}
	a.terminal = p
	terminalOwners[p.view] = a
	windowTitle(w, "APKC · Terminal Android guest")
	windowTransient(w, a.window)
	windowSize(w, 650, 420)
	body := box(true, 5)
	bar := box(false, 8)
	pack(bar, p.status, true)
	pack(bar, button("Siguiente PTY", func() {
		ts := terminalSnapshots(a.model)
		for i, t := range ts {
			if t.FD == p.fd && t.PID == p.pid {
				t = ts[(i+1)%len(ts)]
				p.fd, p.pid = t.FD, t.PID
				p.output = nil
				p.lastSize = ""
				terminalReset(p.view, 1, 1)
				break
			}
		}
		a.refreshTerminal()
	}), false)
	pack(body, bar, false)
	pack(body, p.view, true)
	containerAdd(w, body)
	signalConnect(p.view, "commit", terminalCommit, 0, 0, 0)
	connect(w, "destroy", func(widget) {
		delete(terminalOwners, p.view)
		if a.terminal == p {
			a.terminal = nil
		}
	})
	widgetShowAll(w)
	windowPresent(w)
	widgetFocus(p.view)
	a.refreshTerminal()
}
func (a *frontend) refreshTerminal() {
	p := a.terminal
	if p == nil {
		return
	}
	if p.epoch != a.epoch {
		p.epoch = a.epoch
		p.fd = -1
		p.pid = 0
		p.output = nil
		p.lastSize = ""
		terminalReset(p.view, 1, 1)
	}
	ts := terminalSnapshots(a.model)
	var picked *terminalSnapshot
	for i := range ts {
		if ts[i].FD == p.fd && ts[i].PID == p.pid {
			picked = &ts[i]
			break
		}
	}
	if picked == nil && len(ts) > 0 {
		picked = &ts[len(ts)-1]
		for i := len(ts) - 1; i >= 0; i-- {
			if ts[i].Connected && ts[i].Running {
				picked = &ts[i]
				break
			}
		}
		p.fd, p.pid = picked.FD, picked.PID
		p.output = nil
		p.lastSize = ""
		terminalReset(p.view, 1, 1)
	}
	if picked == nil {
		terminalInput(p.view, 0)
		labelText(p.status, "No hay PTY publicada por el guest")
		return
	}
	t := *picked
	labelText(p.status, fmt.Sprintf("FD %d · PID %d · %d×%d · activa: %t", t.FD, t.PID, t.Columns, t.Rows, t.Running && t.Connected))
	active := t.Running && t.Connected
	if active {
		terminalInput(p.view, 1)
	} else {
		terminalInput(p.view, 0)
	}
	data := terminalBytes(t)
	if !bytes.HasPrefix(data, p.output) {
		terminalReset(p.view, 1, 1)
		p.output = nil
	}
	if len(data) > len(p.output) {
		chunk := data[len(p.output):]
		terminalFeed(p.view, &chunk[0], int64(len(chunk)))
		p.output = append([]byte(nil), data...)
	}
}
func (a *frontend) resizeTerminal() {
	p := a.terminal
	if p == nil || a.saving || a.session == nil || !a.terminalConnected(p.fd, p.pid) || time.Since(p.lastResize) < 250*time.Millisecond {
		return
	}
	rows, cols := terminalRows(p.view), terminalCols(p.view)
	xp, yp := cols*terminalCharW(p.view), rows*terminalCharH(p.view)
	if rows < 1 || cols < 1 || rows > 65535 || cols > 65535 || xp > 65535 || yp > 65535 {
		return
	}
	size := fmt.Sprintf("%d:%d:%d:%d:%d:%d", p.fd, p.pid, rows, cols, xp, yp)
	if size == p.lastSize {
		return
	}
	p.lastSize = size
	p.lastResize = time.Now()
	a.event([]string{"--pty-redimensionar", size}, "", -1)
}
