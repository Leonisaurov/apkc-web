package nativearm64

import (
	"fmt"
	"strings"
	"testing"
)

type testVirtualFiles map[string][]byte

func (files testVirtualFiles) ReadFile(path string) ([]byte, error) {
	contents, ok := files[path]
	if !ok {
		return nil, fmt.Errorf("guest path %q does not exist", path)
	}
	return append([]byte(nil), contents...), nil
}

func (files testVirtualFiles) ReadProcessFile(path string) ([]byte, error) {
	return files.ReadFile(path)
}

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

func TestRunVirtualProcessReturnsOwnedCommandOutput(t *testing.T) {
	result := RunVirtualProcess(VirtualSubprocessRequest{
		Executable: "/system/bin/sh", Arguments: []string{"sh", "-c", "printf '%s' guest"},
	})
	if string(result.Stdout) != "guest" || len(result.Stderr) != 0 || result.ExitCode != 0 {
		t.Fatalf("virtual process result = stdout %q stderr %q exit %d",
			result.Stdout, result.Stderr, result.ExitCode)
	}
	unsupported := RunVirtualProcess(VirtualSubprocessRequest{
		Executable: "/system/bin/unknown", Arguments: []string{"unknown"},
	})
	if unsupported.ExitCode != 127 || len(unsupported.Stderr) == 0 {
		t.Fatalf("unsupported guest executable result = stdout %q stderr %q exit %d",
			unsupported.Stdout, unsupported.Stderr, unsupported.ExitCode)
	}
}

func TestVirtualSubprocessValidationIsSharedByPublicAndGuestEntryPoints(t *testing.T) {
	tooManyArguments := make([]string, 257)
	tooManyEnvironment := make([]string, 257)
	cases := []struct {
		name    string
		request VirtualSubprocessRequest
		want    string
	}{
		{
			name: "argument count",
			request: VirtualSubprocessRequest{
				Executable: "/system/bin/getprop", Arguments: tooManyArguments,
			},
			want: "virtual subprocess exceeds the argument or environment limit",
		},
		{
			name: "environment count",
			request: VirtualSubprocessRequest{
				Executable: "/system/bin/getprop", Environment: tooManyEnvironment,
			},
			want: "virtual subprocess exceeds the argument or environment limit",
		},
		{
			name:    "executable path length",
			request: VirtualSubprocessRequest{Executable: "/" + strings.Repeat("x", 4096)},
			want:    "invalid virtual subprocess executable or working directory",
		},
		{
			name:    "argument NUL",
			request: VirtualSubprocessRequest{Executable: "/system/bin/getprop", Arguments: []string{"bad\x00arg"}},
			want:    "virtual subprocess string exceeds 4096 bytes or contains NUL",
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			result := RunVirtualProcess(test.request)
			if result.ExitCode != 2 || string(result.Stderr) != "apkc: "+test.want+"\n" ||
				len(result.Stdout) != 0 || len(result.Dispatched) != 0 {
				t.Fatalf("RunVirtualProcess invalid request = stdout %q stderr %q exit %d trace %+v",
					result.Stdout, result.Stderr, result.ExitCode, result.Dispatched)
			}
			runtime, err := NewGuest(34)
			if err != nil {
				t.Fatal(err)
			}
			if err := runtime.SetNextVirtualSubprocess(test.request); err == nil || err.Error() != test.want {
				t.Fatalf("SetNextVirtualSubprocess error = %v, want %q", err, test.want)
			}
			if runtime.nextSubprocess != nil {
				t.Fatal("invalid request was copied into guest state")
			}
		})
	}
}

func TestVirtualSubprocessExecutionRetainsBoundedGuestDiagnostics(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	master, _, err := runtime.OpenVirtualPTYPair()
	if err != nil {
		t.Fatal(err)
	}
	runtime.subprocessPTYMasterFD = master
	if err := runtime.SetNextVirtualSubprocess(VirtualSubprocessRequest{
		Executable: "/system/bin/sh", WorkingDirectory: "/data/user/0/app",
		Arguments:   []string{"sh", "-c", "printf '%s' bootstrap"},
		Environment: []string{"TOKEN=private-value"},
	}); err != nil {
		t.Fatal(err)
	}
	if _, errno, err := runtime.startVirtualSubprocess(); err != nil || errno != 0 {
		t.Fatalf("startVirtualSubprocess() errno=%d err=%v", errno, err)
	}
	entries := runtime.VirtualSubprocessExecutions()
	if len(entries) != 1 {
		t.Fatalf("virtual execution diagnostics = %+v, want one child", entries)
	}
	entry := entries[0]
	if entry.Executable != "/system/bin/sh" || entry.WorkingDirectory != "/data/user/0/app" ||
		len(entry.Arguments) != 3 || entry.ExitCode != 0 || string(entry.Stdout) != "bootstrap" ||
		len(entry.Stderr) != 0 {
		t.Fatalf("virtual execution diagnostic = %+v", entry)
	}
	entry.Arguments[0] = "changed"
	entry.Stdout[0] = '!'
	entries = runtime.VirtualSubprocessExecutions()
	if entries[0].Arguments[0] != "sh" || string(entries[0].Stdout) != "bootstrap" {
		t.Fatalf("virtual execution diagnostics share mutable backing data: %+v", entries[0])
	}
}

func TestRunVirtualProcessDispatchesGuestScriptShebangInGo(t *testing.T) {
	const scriptPath = "/data/user/0/app/files/bin/setup.sh"
	filesystem := testVirtualFiles{scriptPath: []byte("#!/system/bin/sh\necho script-ran\n")}
	result := RunVirtualProcess(VirtualSubprocessRequest{
		Executable: scriptPath, Arguments: []string{scriptPath}, Filesystem: filesystem,
	})
	if result.ExitCode != 0 || string(result.Stdout) != "script-ran\n" || len(result.Stderr) != 0 {
		t.Fatalf("script shebang result = stdout %q stderr %q exit %d",
			result.Stdout, result.Stderr, result.ExitCode)
	}

	result = RunVirtualProcess(VirtualSubprocessRequest{
		Executable: "/system/bin/bash", Arguments: []string{"bash", scriptPath}, Filesystem: filesystem,
	})
	if result.ExitCode != 0 || string(result.Stdout) != "script-ran\n" || len(result.Stderr) != 0 {
		t.Fatalf("explicit shell script result = stdout %q stderr %q exit %d",
			result.Stdout, result.Stderr, result.ExitCode)
	}
}

func TestRunVirtualProcessGetpropUsesAndroidGuestProfile(t *testing.T) {
	result := RunVirtualProcess(VirtualSubprocessRequest{
		Executable: "/system/bin/getprop", Arguments: []string{"/system/bin/getprop"},
	})
	if result.ExitCode != 0 || !strings.Contains(string(result.Stdout), "[ro.build.version.sdk]: [35]\n") ||
		!strings.Contains(string(result.Stdout), "[ro.build.version.release]: [15]\n") ||
		!strings.Contains(string(result.Stdout), "[ro.product.cpu.abi]: [arm64-v8a]\n") ||
		!strings.Contains(string(result.Stdout), "[ro.product.model]: [APKC Virtual Device]\n") {
		t.Fatalf("getprop result = stdout %q stderr %q exit %d", result.Stdout, result.Stderr, result.ExitCode)
	}

	result = RunVirtualProcess(VirtualSubprocessRequest{
		Executable: "/system/bin/getprop", Arguments: []string{"/system/bin/getprop", "ro.product.cpu.abilist"},
	})
	if result.ExitCode != 0 || string(result.Stdout) != "arm64-v8a\n" || len(result.Stderr) != 0 {
		t.Fatalf("getprop key result = stdout %q stderr %q exit %d", result.Stdout, result.Stderr, result.ExitCode)
	}
	result = RunVirtualProcess(VirtualSubprocessRequest{
		Executable: "/system/bin/getprop", Arguments: []string{"/system/bin/getprop", "ro.apkc.unknown"},
	})
	if result.ExitCode != 0 || string(result.Stdout) != "\n" {
		t.Fatalf("getprop unknown property = stdout %q exit %d, want an empty line", result.Stdout, result.ExitCode)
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
