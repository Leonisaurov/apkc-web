package nativearm64

import (
	"testing"
)

func TestVirtualBashASTCapturesGuestUIDAndChecksTermuxEnvironment(t *testing.T) {
	const scriptPath = "/data/data/com.termux/files/usr/bin/bootstrap.sh"
	script := []byte("#!/system/bin/bash\n" +
		"export BASH_TEST=enabled\n" +
		"ensure_running_with_termux_uid() {\n" +
		"  local uid\n" +
		"  local return_value\n" +
		"  uid=\"$(id -u 2>&1)\"\n" +
		"  return_value=$?\n" +
		"  if [ $return_value -ne 0 ]; then return $return_value; fi\n" +
		"  if [[ ! \"$uid\" =~ ^[0-9]+$ ]]; then return 1; fi\n" +
		"  if [[ -n \"$TERMUX__UID\" ]] && [[ \"$uid\" != \"$TERMUX__UID\" ]]; then return 1; fi\n" +
		"  printf '%s:%s\\n' \"$uid\" \"$return_value\"\n" +
		"}\n" +
		"ensure_running_with_termux_uid\n")
	result := RunVirtualProcess(VirtualSubprocessRequest{
		Executable: scriptPath, Arguments: []string{scriptPath},
		Environment: []string{"TERMUX__UID=10000"}, GuestUID: 10000,
		Filesystem: testVirtualFiles{scriptPath: script},
	})
	if result.ExitCode != 0 || string(result.Stdout) != "10000:0\n" || len(result.Stderr) != 0 {
		t.Fatalf("guest UID AST result = stdout %q stderr %q exit %d", result.Stdout, result.Stderr, result.ExitCode)
	}
	if len(result.Dispatched) == 0 || result.Dispatched[0].Name != "id" ||
		len(result.Dispatched[0].Options) != 1 || result.Dispatched[0].Options[0] != "-u" {
		t.Fatalf("guest UID command trace = %+v, want id -u", result.Dispatched)
	}
}

func TestVirtualBashCommandSubstitutionMergesStderrAndStripsTrailingNewlines(t *testing.T) {
	const scriptPath = "/data/data/com.termux/files/usr/bin/redirection.sh"
	script := []byte("#!/system/bin/bash\n" +
		"captured=\"$(id -v 2>&1)\"\n" +
		"status=$?\n" +
		"printf '%s|%s\\n' \"$status\" \"$captured\"\n")
	result := RunVirtualProcess(VirtualSubprocessRequest{
		Executable: scriptPath, Arguments: []string{scriptPath}, GuestUID: 10000,
		Filesystem: testVirtualFiles{scriptPath: script},
	})
	if result.ExitCode != 0 || string(result.Stdout) != "2|id: unsupported arguments\n" || len(result.Stderr) != 0 {
		t.Fatalf("command substitution result = stdout %q stderr %q exit %d",
			result.Stdout, result.Stderr, result.ExitCode)
	}
	if len(result.Dispatched) < 1 || result.Dispatched[0].Name != "id" ||
		len(result.Dispatched[0].Options) != 0 {
		t.Fatalf("command dispatch trace = %+v", result.Dispatched)
	}
}
