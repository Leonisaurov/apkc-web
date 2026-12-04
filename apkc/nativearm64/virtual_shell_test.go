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

func TestRunVirtualShellRejectsInteractiveAndUnsupportedExecutables(t *testing.T) {
	tests := []struct {
		name       string
		executable string
		arguments  []string
		want       string
	}{
		{name: "interactive", executable: "/system/bin/sh", arguments: []string{"sh"}, want: "apkc: interactive shell is not implemented\n"},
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
}
