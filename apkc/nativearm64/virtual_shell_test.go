package nativearm64

import "testing"

func TestRunVirtualShellSupportedCommandsAndExitCodes(t *testing.T) {
	tests := []struct {
		name    string
		request VirtualSubprocessRequest
		stdout  string
		stderr  string
		status  int
	}{
		{
			name:    "printf",
			request: VirtualSubprocessRequest{Executable: "/system/bin/sh", Arguments: []string{"sh", "-c", "printf Termux"}},
			stdout:  "Termux",
		},
		{
			name:    "empty command is a successful shell invocation",
			request: VirtualSubprocessRequest{Executable: "/system/bin/sh", Arguments: []string{"sh", "-c", ""}},
		},
		{
			name:    "working directory and cd",
			request: VirtualSubprocessRequest{Executable: "/system/bin/sh", WorkingDirectory: "/home/user", Arguments: []string{"sh", "-c", "cd ../tmp; pwd"}},
			stdout:  "/home/tmp\n",
		},
		{
			name:    "false",
			request: VirtualSubprocessRequest{Executable: "/system/bin/sh", Arguments: []string{"sh", "-c", "false"}},
			status:  1,
		},
		{
			name:    "exit status",
			request: VirtualSubprocessRequest{Executable: "/system/bin/sh", Arguments: []string{"sh", "-c", "exit 7"}},
			status:  7,
		},
		{
			name:    "unknown command",
			request: VirtualSubprocessRequest{Executable: "/system/bin/sh", Arguments: []string{"sh", "-c", "missing-command"}},
			stderr:  "missing-command: command not found\n",
			status:  127,
		},
		{
			name:    "unsupported shell operator",
			request: VirtualSubprocessRequest{Executable: "/system/bin/sh", Arguments: []string{"sh", "-c", "echo one && echo two"}},
			stderr:  "sh: shell operator '&' is not implemented\n",
			status:  2,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := runVirtualShell(test.request)
			if string(result.stdout) != test.stdout || string(result.stderr) != test.stderr || result.exitCode != test.status {
				t.Fatalf("runVirtualShell()=(%q,%q,%d), want (%q,%q,%d)",
					result.stdout, result.stderr, result.exitCode, test.stdout, test.stderr, test.status)
			}
		})
	}
}

func TestRunVirtualShellStartsInteractiveAndRejectsUnsupportedExecutables(t *testing.T) {
	tests := []struct {
		name       string
		executable string
		arguments  []string
		want       string
	}{
		{name: "unsupported executable", executable: "/system/bin/toybox", arguments: []string{"toybox"}, want: "apkc: unsupported executable: /system/bin/toybox\n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := runVirtualShell(VirtualSubprocessRequest{Executable: test.executable, Arguments: test.arguments})
			if result.exitCode != 127 || string(result.stderr) != test.want {
				t.Fatalf("runVirtualShell()=(%q,%d), want (%q,127)", result.stderr, result.exitCode, test.want)
			}
		})
	}
	interactive := runVirtualShell(VirtualSubprocessRequest{
		Executable: "/system/bin/sh", WorkingDirectory: "/home/user",
		Arguments: []string{"sh", "-l"}, Environment: []string{"HOME=/home/user"},
	})
	if !interactive.running || interactive.session == nil || string(interactive.stdout) != "$ " || interactive.exitCode != 0 {
		t.Fatalf("interactive shell start=(%q,%d,running=%v,session=%v), want prompt and live session",
			interactive.stdout, interactive.exitCode, interactive.running, interactive.session != nil)
	}
}

func TestVirtualShellSessionPersistsInputWorkingDirectoryAndExitStatus(t *testing.T) {
	started := runVirtualShell(VirtualSubprocessRequest{
		Executable: "/system/bin/sh", WorkingDirectory: "/home/user",
		Arguments: []string{"sh", "-l"}, Environment: []string{"HOME=/home/user"},
	})
	if started.session == nil {
		t.Fatal("interactive shell did not create a persistent session")
	}
	input := []byte("pwd\r\ncd /tmp\npwd\nexit 7\r")
	result, err := started.session.writeInput(input)
	if err != nil {
		t.Fatal(err)
	}
	wantOutput := "pwd\r\n/home/user\n$ cd /tmp\r\n$ pwd\r\n/tmp\n$ exit 7\r\n"
	if string(result.stdout) != wantOutput || result.running || result.exitCode != 7 {
		t.Fatalf("interactive input=(%q,%d,running=%v), want (%q,7,false)",
			result.stdout, result.exitCode, result.running, wantOutput)
	}
	if _, err := started.session.writeInput([]byte("pwd\r")); err == nil {
		t.Fatal("exited shell accepted more input")
	}
}
