package nativearm64

import (
	"bytes"
	"io/fs"
	"strconv"
	"strings"
	"testing"
)

type testVirtualSymlinkFiles struct {
	testVirtualFiles
	links map[string]string
}

type testVirtualStatFiles struct {
	testVirtualFiles
	directories map[string]bool
}

type testVirtualGlobFiles struct {
	testVirtualFiles
	matches   map[string][]string
	requested []string
}

type testVirtualOwnerExecuteFiles struct {
	testVirtualFiles
	chmodmed []string
}

type testVirtualAlternativeFiles struct {
	testVirtualFiles
	installs []virtualAlternativeInstall
	err      error
}

type testVirtualSystemPropertyFiles struct {
	testVirtualFiles
	properties map[string]string
}

type testVirtualGuestMutationFiles struct {
	testVirtualFiles
	directories []string
	removed     []string
	copied      [][2]string
	pseudoPath  string
	pseudoData  []byte
}

type virtualAlternativeInstall struct {
	name     string
	link     string
	target   string
	priority int32
}

type testVirtualWorkingDirFiles struct {
	testVirtualOwnerExecuteFiles
	directories map[string]bool
	executable  map[string]bool
}

type testVirtualOversizedScriptFiles struct {
	testVirtualWorkingDirFiles
	oversizedPath string
}

func (files *testVirtualStatFiles) Stat(path string) (VirtualPathInfo, error) {
	if files.directories[path] {
		return VirtualPathInfo{IsDir: true}, nil
	}
	if _, exists := files.testVirtualFiles[path]; exists {
		return VirtualPathInfo{}, nil
	}
	return VirtualPathInfo{}, fs.ErrNotExist
}

func (files *testVirtualGlobFiles) Glob(pattern string) ([]string, error) {
	files.requested = append(files.requested, pattern)
	return append([]string(nil), files.matches[pattern]...), nil
}

func (files *testVirtualOwnerExecuteFiles) ChmodOwnerExecute(path string) error {
	if _, exists := files.testVirtualFiles[path]; !exists {
		return fs.ErrNotExist
	}
	files.chmodmed = append(files.chmodmed, path)
	return nil
}

func (files *testVirtualAlternativeFiles) InstallAlternative(name, link, target string, priority int32) error {
	files.installs = append(files.installs, virtualAlternativeInstall{
		name: name, link: link, target: target, priority: priority,
	})
	return files.err
}

func (files testVirtualSystemPropertyFiles) GetSystemProperty(name string) (string, bool) {
	value, ok := files.properties[name]
	return value, ok
}

func (files *testVirtualGuestMutationFiles) MkdirAll(path string) error {
	files.directories = append(files.directories, path)
	return nil
}

func (files *testVirtualGuestMutationFiles) RemoveFile(path string) error {
	files.removed = append(files.removed, path)
	return nil
}

func (files *testVirtualGuestMutationFiles) CopyFile(source, destination string) error {
	files.copied = append(files.copied, [2]string{source, destination})
	return nil
}

func (files *testVirtualGuestMutationFiles) ReadPseudoFile(path string) ([]byte, bool, error) {
	if path != files.pseudoPath {
		return nil, false, nil
	}
	return append([]byte(nil), files.pseudoData...), true, nil
}

func (files *testVirtualWorkingDirFiles) Stat(path string) (VirtualPathInfo, error) {
	const root = "/data/data/com.termux/files/usr"
	if path == root || strings.HasPrefix(path, root+"/") {
		if files.directories[path] {
			return VirtualPathInfo{IsDir: true, UID: 10000, GID: 10000}, nil
		}
		if _, exists := files.testVirtualFiles[path]; exists {
			return VirtualPathInfo{IsExecutable: files.executable[path], UID: 10000, GID: 10000}, nil
		}
		return VirtualPathInfo{}, fs.ErrNotExist
	}
	return VirtualPathInfo{}, fs.ErrPermission
}

func (files *testVirtualWorkingDirFiles) ChmodOwnerExecute(path string) error {
	if err := files.testVirtualOwnerExecuteFiles.ChmodOwnerExecute(path); err != nil {
		return err
	}
	if files.executable == nil {
		files.executable = make(map[string]bool)
	}
	files.executable[path] = true
	return nil
}

func (files *testVirtualOversizedScriptFiles) ReadFile(path string) ([]byte, error) {
	if path == files.oversizedPath {
		return nil, ErrVirtualShellSourceTooLarge
	}
	return files.testVirtualWorkingDirFiles.testVirtualOwnerExecuteFiles.testVirtualFiles.ReadFile(path)
}

func (files *testVirtualSymlinkFiles) Symlink(target, linkpath string) error {
	if _, exists := files.testVirtualFiles[linkpath]; exists {
		return fs.ErrExist
	}
	if _, exists := files.links[linkpath]; exists {
		return fs.ErrExist
	}
	files.links[linkpath] = target
	return nil
}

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

func TestVirtualBashSourcesGuestProfileWithTildeAndReturn(t *testing.T) {
	const scriptPath = "/data/data/com.termux/files/usr/bin/profile-test.sh"
	const profilePath = "/data/data/com.termux/files/home/.bashrc"
	files := testVirtualFiles{
		scriptPath:  []byte("#!/system/bin/bash\n. ~/.bashrc inner\nprintf '%s|%s|%s|%s\\n' \"$ANSWER\" \"$SOURCED_ARG\" \"$1\" \"$HOME\"\n"),
		profilePath: []byte("ANSWER=loaded\nSOURCED_ARG=$1\nreturn 7\nANSWER=late\n"),
	}
	result := RunVirtualProcess(VirtualSubprocessRequest{
		Executable: scriptPath, Arguments: []string{scriptPath, "outer"},
		Environment: []string{"HOME=/data/data/com.termux/files/home"}, Filesystem: files,
	})
	if result.ExitCode != 0 || string(result.Stdout) != "loaded|inner|outer|/data/data/com.termux/files/home\n" || len(result.Stderr) != 0 {
		t.Fatalf("sourced profile result = stdout %q stderr %q exit %d", result.Stdout, result.Stderr, result.ExitCode)
	}
}

func TestVirtualBashTestChecksGuestOwnerAndGroup(t *testing.T) {
	const scriptPath = "/data/data/com.termux/files/usr/bin/owner-test.sh"
	const filePath = "/data/data/com.termux/files/usr/etc/termux/profile"
	files := &testVirtualWorkingDirFiles{
		testVirtualOwnerExecuteFiles: testVirtualOwnerExecuteFiles{testVirtualFiles: testVirtualFiles{
			scriptPath: []byte("#!/system/bin/bash\nif [ -G " + filePath + " ] && [ -O " + filePath + " ]; then echo owned; else exit 9; fi\n"),
			filePath:   []byte("profile"),
		}},
		directories: map[string]bool{}, executable: map[string]bool{},
	}
	result := RunVirtualProcess(VirtualSubprocessRequest{
		Executable: scriptPath, Arguments: []string{scriptPath}, GuestUID: 10000, Filesystem: files,
	})
	if result.ExitCode != 0 || string(result.Stdout) != "owned\n" || len(result.Stderr) != 0 {
		t.Fatalf("owner/group test = stdout %q stderr %q exit %d", result.Stdout, result.Stderr, result.ExitCode)
	}
}

func TestCompareDebianVersions(t *testing.T) {
	tests := []struct {
		left, right string
		want        int
	}{
		{left: "0.118.3", right: "0.119.0", want: -1},
		{left: "1.0~rc1", right: "1.0", want: -1},
		{left: "1.0", right: "1.0-0", want: 0},
		{left: "2:1.0", right: "10:1.0", want: -1},
		{left: "1.10", right: "1.9", want: 1},
		{left: "1.0-2", right: "1.0-1", want: 1},
		{left: "1.01", right: "1.1", want: 0},
	}
	for _, test := range tests {
		got, err := compareDebianVersions(test.left, test.right)
		if err != nil || got != test.want {
			t.Errorf("compareDebianVersions(%q, %q) = %d, %v; want %d", test.left, test.right, got, err, test.want)
		}
	}
	if _, err := compareDebianVersions("", "1.0"); err == nil {
		t.Fatal("empty version operand was accepted")
	}
}

func TestVirtualBashLoginBuiltinsAndDevNullRedirection(t *testing.T) {
	const workDir = "/data/data/com.termux/files/usr"
	const filePath = workDir + "/etc/bash.bashrc"
	filesystem := &testVirtualWorkingDirFiles{
		testVirtualOwnerExecuteFiles: testVirtualOwnerExecuteFiles{
			testVirtualFiles: testVirtualFiles{filePath: []byte("fixture")},
		},
		directories: map[string]bool{workDir: true, workDir + "/etc": true},
	}
	script := "printf hidden 1>/dev/null; test -f " + filePath + " && printf 'found\\n'; " +
		"for item in one two; do printf '%s\\n' \"$item\"; break; done; command -v printf; exec"
	result := RunVirtualProcess(VirtualSubprocessRequest{
		Executable: "/system/bin/sh", WorkingDirectory: workDir,
		Arguments: []string{"sh", "-c", script}, Environment: []string{"PATH=/system/bin"},
		Filesystem: filesystem,
	})
	if result.ExitCode != 0 || string(result.Stdout) != "found\none\nprintf\n" || len(result.Stderr) != 0 {
		t.Fatalf("login builtins result = stdout %q stderr %q exit %d", result.Stdout, result.Stderr, result.ExitCode)
	}
}

func TestVirtualBashLNUsesGuestSymlinkCapabilityAndKeepsTracePrivate(t *testing.T) {
	const scriptPath = "/data/data/com.termux/files/usr/bin/bootstrap.sh"
	const workDir = "/data/data/com.termux/files/usr/etc/termux/bootstrap"
	const linkPath = workDir + "/termux-bootstrap-second-stage.sh.lock"
	script := []byte("#!/system/bin/bash\nln -s termux-bootstrap-second-stage.sh termux-bootstrap-second-stage.sh.lock\n")
	files := &testVirtualSymlinkFiles{
		testVirtualFiles: testVirtualFiles{scriptPath: script},
		links:            make(map[string]string),
	}
	result := RunVirtualProcess(VirtualSubprocessRequest{
		Executable: scriptPath, Arguments: []string{scriptPath}, WorkingDirectory: workDir,
		Filesystem: files, GuestUID: 10000,
	})
	if result.ExitCode != 0 || len(result.Stdout) != 0 || len(result.Stderr) != 0 {
		t.Fatalf("ln -s result = stdout %q stderr %q exit %d", result.Stdout, result.Stderr, result.ExitCode)
	}
	if files.links[linkPath] != "termux-bootstrap-second-stage.sh" {
		t.Fatalf("guest link target = %q, want untouched relative target", files.links[linkPath])
	}
	if len(result.Dispatched) != 1 || result.Dispatched[0].Name != "ln" ||
		len(result.Dispatched[0].Options) != 1 || result.Dispatched[0].Options[0] != "-s" {
		t.Fatalf("guest command trace = %+v, want only ln -s with no operands", result.Dispatched)
	}
}

func TestVirtualBashLNSurfacesDanglingLinkEEXIST(t *testing.T) {
	const scriptPath = "/data/data/com.termux/files/usr/bin/bootstrap.sh"
	const linkPath = "/data/data/com.termux/files/usr/etc/termux/bootstrap/lock"
	script := []byte("#!/system/bin/bash\nln -s target lock\n")
	files := &testVirtualSymlinkFiles{
		testVirtualFiles: testVirtualFiles{scriptPath: script},
		links:            map[string]string{linkPath: "missing-target"},
	}
	result := RunVirtualProcess(VirtualSubprocessRequest{
		Executable: scriptPath, Arguments: []string{scriptPath},
		WorkingDirectory: "/data/data/com.termux/files/usr/etc/termux/bootstrap", Filesystem: files,
	})
	if result.ExitCode != 1 || !strings.Contains(string(result.Stderr), "File exists") {
		t.Fatalf("ln dangling-link collision = stderr %q exit %d, want EEXIST/status 1", result.Stderr, result.ExitCode)
	}
	if files.links[linkPath] != "missing-target" {
		t.Fatalf("ln replaced an existing dangling link target: %q", files.links[linkPath])
	}
}

func TestVirtualBashTestDirectoryUsesGuestStatForLegacyAndBashForms(t *testing.T) {
	const scriptPath = "/data/data/com.termux/files/usr/bin/test-directory.sh"
	const workDir = "/data/data/com.termux/files/usr"
	const directory = workDir + "/etc"
	const file = workDir + "/bin/dpkg"
	script := []byte("#!/system/bin/bash\n" +
		"if [ -d etc ]; then echo legacy-dir; fi\n" +
		"if [[ -d bin/dpkg ]]; then echo bad-file; else echo bash-file; fi\n" +
		"if [ -d missing ]; then echo bad-missing; else echo missing-ok; fi\n")
	filesystem := &testVirtualStatFiles{
		testVirtualFiles: testVirtualFiles{scriptPath: script, file: []byte("dpkg")},
		directories:      map[string]bool{directory: true},
	}
	result := RunVirtualProcess(VirtualSubprocessRequest{
		Executable: scriptPath, Arguments: []string{scriptPath}, WorkingDirectory: workDir,
		Filesystem: filesystem,
	})
	if result.ExitCode != 0 || string(result.Stdout) != "legacy-dir\nbash-file\nmissing-ok\n" || len(result.Stderr) != 0 {
		t.Fatalf("test -d result = stdout %q stderr %q exit %d", result.Stdout, result.Stderr, result.ExitCode)
	}
}

func TestVirtualBashForExpandsOnlyBoundedGuestGlobResults(t *testing.T) {
	const scriptPath = "/data/data/com.termux/files/usr/bin/for.sh"
	const workDir = "/data/data/com.termux/files/usr"
	const pattern = workDir + "/var/lib/dpkg/info/*.postinst"
	script := []byte("#!/system/bin/bash\n" +
		"for script_path in \"${TERMUX_PREFIX}/var/lib/dpkg/info/\"*.postinst; do echo \"$script_path\"; done\n")
	files := &testVirtualGlobFiles{
		testVirtualFiles: testVirtualFiles{scriptPath: script},
		matches: map[string][]string{pattern: {
			pattern[:len(pattern)-len("*.postinst")] + "alpha.postinst",
			pattern[:len(pattern)-len("*.postinst")] + "beta.postinst",
		}},
	}
	result := RunVirtualProcess(VirtualSubprocessRequest{
		Executable: scriptPath, Arguments: []string{scriptPath}, WorkingDirectory: workDir,
		Environment: []string{"TERMUX_PREFIX=" + workDir}, Filesystem: files,
	})
	want := pattern[:len(pattern)-len("*.postinst")] + "alpha.postinst\n" +
		pattern[:len(pattern)-len("*.postinst")] + "beta.postinst\n"
	if result.ExitCode != 0 || string(result.Stdout) != want || len(result.Stderr) != 0 {
		t.Fatalf("bounded guest for glob = stdout %q stderr %q exit %d; want %q", result.Stdout, result.Stderr, result.ExitCode, want)
	}
	if len(files.requested) != 1 || files.requested[0] != pattern {
		t.Fatalf("guest glob requests = %q, want only %q", files.requested, pattern)
	}
}

func TestVirtualBashForKeepsNoMatchLiteralAndRejectsUnboundedItems(t *testing.T) {
	const scriptPath = "/data/data/com.termux/files/usr/bin/for.sh"
	const workDir = "/data/data/com.termux/files/usr"
	const pattern = workDir + "/missing/*.postinst"
	script := []byte("#!/system/bin/bash\nfor script_path in missing/*.postinst; do echo \"$script_path\"; done\n")
	files := &testVirtualGlobFiles{testVirtualFiles: testVirtualFiles{scriptPath: script}, matches: map[string][]string{}}
	result := RunVirtualProcess(VirtualSubprocessRequest{
		Executable: scriptPath, Arguments: []string{scriptPath}, WorkingDirectory: workDir, Filesystem: files,
	})
	if result.ExitCode != 0 || string(result.Stdout) != "missing/*.postinst\n" || len(result.Stderr) != 0 {
		t.Fatalf("unmatched guest glob = stdout %q stderr %q exit %d, want literal fallback", result.Stdout, result.Stderr, result.ExitCode)
	}

	items := make([]string, maxVirtualShellForItems+1)
	for index := range items {
		items[index] = "item"
	}
	var source strings.Builder
	source.WriteString("#!/system/bin/bash\nfor item in")
	for range items {
		source.WriteString(" item")
	}
	source.WriteString("; do echo bad; done\n")
	tooMany := RunVirtualProcess(VirtualSubprocessRequest{
		Executable: scriptPath, Arguments: []string{scriptPath},
		Filesystem: testVirtualFiles{scriptPath: []byte(source.String())},
	})
	if tooMany.ExitCode != 124 || len(tooMany.Stdout) != 0 || !strings.Contains(string(tooMany.Stderr), "for loop exceeds") {
		t.Fatalf("oversized for loop = stdout %q stderr %q exit %d", tooMany.Stdout, tooMany.Stderr, tooMany.ExitCode)
	}
}

func TestVirtualBashChmodOwnerExecuteRecordsOnlySuccessfulGuestPath(t *testing.T) {
	const scriptPath = "/data/data/com.termux/files/usr/bin/chmod.sh"
	const workDir = "/data/data/com.termux/files/usr/var/lib/dpkg/info"
	const target = workDir + "/nano.postinst"
	script := []byte("#!/system/bin/bash\nchmod u+x nano.postinst\n")
	files := &testVirtualOwnerExecuteFiles{testVirtualFiles: testVirtualFiles{
		scriptPath: script, target: []byte("#!/system/bin/sh\n"),
	}}
	result := RunVirtualProcess(VirtualSubprocessRequest{
		Executable: scriptPath, Arguments: []string{scriptPath}, WorkingDirectory: workDir,
		Filesystem: files,
	})
	if result.ExitCode != 0 || len(result.Stderr) != 0 || strings.Join(files.chmodmed, "\n") != target {
		t.Fatalf("chmod u+x = stdout %q stderr %q exit %d; mutated paths %q", result.Stdout, result.Stderr, result.ExitCode, files.chmodmed)
	}
	wantTrace := []VirtualShellCommandTrace{{Name: "chmod", Options: []string{"u+x"}, Path: target}}
	if len(result.Dispatched) != len(wantTrace) || result.Dispatched[0].Name != wantTrace[0].Name ||
		strings.Join(result.Dispatched[0].Options, ",") != "u+x" || result.Dispatched[0].Path != target {
		t.Fatalf("chmod trace = %+v, want %+v", result.Dispatched, wantTrace)
	}
	invalid := RunVirtualProcess(VirtualSubprocessRequest{
		Executable: scriptPath, Arguments: []string{scriptPath},
		Filesystem: testVirtualFiles{scriptPath: []byte("#!/system/bin/bash\nchmod a+x nano.postinst\n")},
	})
	if invalid.ExitCode != 2 || !strings.Contains(string(invalid.Stderr), "only chmod u+x PATH is supported") {
		t.Fatalf("unsupported chmod form = stderr %q exit %d", invalid.Stderr, invalid.ExitCode)
	}
}

func TestVirtualBashUpdateAlternativesDispatchesOnlyBoundedInstall(t *testing.T) {
	const scriptPath = "/data/data/com.termux/files/usr/var/lib/dpkg/info/nano.postinst"
	const link = "/data/data/com.termux/files/usr/bin/editor"
	const target = "/data/data/com.termux/files/usr/bin/nano"
	script := []byte("#!/system/bin/bash\nupdate-alternatives --install " + link + " editor " + target + " 20\n")
	files := &testVirtualAlternativeFiles{testVirtualFiles: testVirtualFiles{scriptPath: script}}
	result := RunVirtualProcess(VirtualSubprocessRequest{
		Executable: scriptPath, Arguments: []string{scriptPath},
		WorkingDirectory: "/data/data/com.termux/files/usr/var/lib/dpkg/info", Filesystem: files,
	})
	if result.ExitCode != 0 || len(result.Stdout) != 0 || len(result.Stderr) != 0 {
		t.Fatalf("update-alternatives --install = stdout %q stderr %q exit %d", result.Stdout, result.Stderr, result.ExitCode)
	}
	if len(files.installs) != 1 || files.installs[0] != (virtualAlternativeInstall{
		name: "editor", link: link, target: target, priority: 20,
	}) {
		t.Fatalf("Go alternative calls = %+v", files.installs)
	}
	if len(result.Dispatched) != 1 || result.Dispatched[0].Name != "update-alternatives" ||
		len(result.Dispatched[0].Options) != 1 || result.Dispatched[0].Options[0] != "--install" ||
		result.Dispatched[0].Path != link || strings.Join(result.Dispatched[0].Arguments, "\n") !=
		strings.Join([]string{"--install", link, "editor", target, "20"}, "\n") {
		t.Fatalf("alternative command trace = %+v", result.Dispatched)
	}
}

func TestVirtualBashIfWithoutMatchingBranchReturnsZero(t *testing.T) {
	const scriptPath = "/data/data/com.termux/files/usr/bin/if-status.sh"
	script := []byte("#!/system/bin/bash\nif [ \"left\" = \"right\" ]; then echo wrong; fi\nprintf '%s\\n' \"$?\"\n")
	result := RunVirtualProcess(VirtualSubprocessRequest{
		Executable: scriptPath, Arguments: []string{scriptPath}, Filesystem: testVirtualFiles{scriptPath: script},
	})
	if result.ExitCode != 0 || string(result.Stdout) != "0\n" || len(result.Stderr) != 0 {
		t.Fatalf("Bash false-if status = stdout %q stderr %q exit %d, want 0", result.Stdout, result.Stderr, result.ExitCode)
	}
}

func TestVirtualBashColonAndShiftOperateOnlyOnGuestPositionals(t *testing.T) {
	const scriptPath = "/data/data/com.termux/files/usr/bin/shift.sh"
	script := []byte("#!/system/bin/bash\n" +
		"inspect() { local first=\"$1\"; :; shift; printf '%s:%s\\n' \"$first\" \"$1\"; }\n" +
		"inspect before after\n")
	result := RunVirtualProcess(VirtualSubprocessRequest{
		Executable: scriptPath, Arguments: []string{scriptPath}, Filesystem: testVirtualFiles{scriptPath: script},
	})
	if result.ExitCode != 0 || string(result.Stdout) != "before:after\n" || len(result.Stderr) != 0 {
		t.Fatalf("guest colon/shift = stdout %q stderr %q exit %d", result.Stdout, result.Stderr, result.ExitCode)
	}
}

func TestVirtualBashTestSupportsBoundedIntegerComparisons(t *testing.T) {
	const scriptPath = "/data/data/com.termux/files/usr/bin/numeric-test.sh"
	script := []byte("#!/system/bin/bash\n" +
		"[ 3 -gt 2 ] && [ 3 -ge 3 ] && [ 3 -eq 3 ] && [ 2 -lt 3 ] && [ 2 -le 2 ] && [ 3 -ne 2 ]\n")
	result := RunVirtualProcess(VirtualSubprocessRequest{
		Executable: scriptPath, Arguments: []string{scriptPath}, Filesystem: testVirtualFiles{scriptPath: script},
	})
	if result.ExitCode != 0 || len(result.Stderr) != 0 {
		t.Fatalf("integer comparisons = stderr %q exit %d", result.Stderr, result.ExitCode)
	}
}

func TestVirtualBashCaseMatchesTermuxNumericPropertyPatterns(t *testing.T) {
	const scriptPath = "/data/data/com.termux/files/usr/var/lib/dpkg/info/termux-exec.postinst"
	script := []byte("#!/system/bin/bash\n" +
		"value=\"$ANDROID__BUILD_VERSION_SDK\"\n" +
		"case \"$value\" in\n" +
		"''|*[!0-9]*) echo invalid ;;\n" +
		"*) echo digits ;;\n" +
		"esac\n")
	for _, tc := range []struct {
		name  string
		value string
		want  string
	}{
		{name: "empty", value: "", want: "invalid\n"},
		{name: "decimal", value: "35", want: "digits\n"},
		{name: "non_decimal", value: "35x", want: "invalid\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := RunVirtualProcess(VirtualSubprocessRequest{
				Executable: scriptPath, Arguments: []string{scriptPath},
				Environment: []string{"ANDROID__BUILD_VERSION_SDK=" + tc.value},
				Filesystem:  testVirtualFiles{scriptPath: script},
			})
			if result.ExitCode != 0 || string(result.Stdout) != tc.want || len(result.Stderr) != 0 {
				t.Fatalf("case for %q = stdout %q stderr %q exit %d, want %q", tc.value, result.Stdout, result.Stderr, result.ExitCode, tc.want)
			}
		})
	}
}

func TestVirtualBashGetpropReadsOnlyExplicitGuestProperty(t *testing.T) {
	const scriptPath = "/data/data/com.termux/files/usr/bin/sdk.sh"
	script := []byte("#!/system/bin/bash\nsdk=\"$(getprop ro.build.version.sdk)\"\nprintf '%s\\n' \"$sdk\"\n")
	files := testVirtualSystemPropertyFiles{
		testVirtualFiles: testVirtualFiles{scriptPath: script},
		properties:       map[string]string{"ro.build.version.sdk": "35"},
	}
	result := RunVirtualProcess(VirtualSubprocessRequest{
		Executable: scriptPath, Arguments: []string{scriptPath}, Filesystem: files,
	})
	if result.ExitCode != 0 || string(result.Stdout) != "35\n" || len(result.Stderr) != 0 {
		t.Fatalf("guest getprop result = stdout %q stderr %q exit %d", result.Stdout, result.Stderr, result.ExitCode)
	}
	unsupported := RunVirtualProcess(VirtualSubprocessRequest{
		Executable: scriptPath, Arguments: []string{scriptPath},
		Filesystem: testVirtualSystemPropertyFiles{
			testVirtualFiles: testVirtualFiles{scriptPath: []byte("#!/system/bin/bash\ngetprop ro.hardware\n")},
			properties:       map[string]string{},
		},
	})
	if unsupported.ExitCode != 2 || !strings.Contains(string(unsupported.Stderr), "property is unsupported") {
		t.Fatalf("unsupported guest getprop = stderr %q exit %d", unsupported.Stderr, unsupported.ExitCode)
	}
}

func TestVirtualBashGuestMutationAppletsStayOnROMCapabilities(t *testing.T) {
	const scriptPath = "/data/data/com.termux/files/usr/bin/guest-mutations.sh"
	const libraryDirectory = "/data/data/com.termux/files/usr/lib"
	const source = libraryDirectory + "/source.so"
	const destination = libraryDirectory + "/active.so"
	script := []byte("#!/system/bin/bash\n" +
		"unset LD_PRELOAD\n" +
		"mkdir -p " + libraryDirectory + "\n" +
		"cat /proc/self/attr/current\n" +
		"cp -a " + source + " " + destination + "\n" +
		"rm -f " + destination + "\n")
	files := &testVirtualGuestMutationFiles{
		testVirtualFiles: testVirtualFiles{scriptPath: script},
		pseudoPath:       "/proc/self/attr/current",
		pseudoData:       []byte("guest-context\n"),
	}
	result := RunVirtualProcess(VirtualSubprocessRequest{
		Executable: scriptPath, Arguments: []string{scriptPath}, Filesystem: files,
		Environment: []string{"LD_PRELOAD=host-must-not-appear"},
	})
	if result.ExitCode != 0 || string(result.Stdout) != "guest-context\n" || len(result.Stderr) != 0 {
		t.Fatalf("Go guest mutation applets = stdout %q stderr %q exit %d", result.Stdout, result.Stderr, result.ExitCode)
	}
	if !equalStrings(files.directories, []string{libraryDirectory}) || !equalStrings(files.removed, []string{destination}) ||
		len(files.copied) != 1 || files.copied[0] != [2]string{source, destination} {
		t.Fatalf("guest ROM requests: mkdir=%q copy=%q remove=%q", files.directories, files.copied, files.removed)
	}
	if len(result.Dispatched) != 3 || result.Dispatched[0].Name != "mkdir" || result.Dispatched[0].Path != libraryDirectory ||
		result.Dispatched[1].Name != "cp" || result.Dispatched[1].Path != destination ||
		result.Dispatched[2].Name != "rm" || result.Dispatched[2].Path != destination {
		t.Fatalf("guest mutation trace = %+v", result.Dispatched)
	}
}

func TestVirtualBashParameterRemovalHandlesShortestPrefixAndSuffix(t *testing.T) {
	const scriptPath = "/data/data/com.termux/files/usr/bin/trim.sh"
	script := []byte("#!/system/bin/bash\n" +
		"value=TERMUX_EXEC__LD_PRELOAD_LIB__LOG_LEVEL\n" +
		"rest=\"${value#?}\"\n" +
		"first=\"${value%\"$rest\"}\"\n" +
		"filename=/data/data/com.termux/files/usr/var/lib/dpkg/info/nano.postinst\n" +
		"basename=\"${filename##*/}\"\n" +
		"printf '%s|%s|%s\\n' \"$first\" \"$rest\" \"$basename\"\n")
	result := RunVirtualProcess(VirtualSubprocessRequest{
		Executable: scriptPath, Arguments: []string{scriptPath}, Filesystem: testVirtualFiles{scriptPath: script},
	})
	if result.ExitCode != 0 || string(result.Stdout) != "T|ERMUX_EXEC__LD_PRELOAD_LIB__LOG_LEVEL|nano.postinst\n" || len(result.Stderr) != 0 {
		t.Fatalf("bounded parameter removal = stdout %q stderr %q exit %d", result.Stdout, result.Stderr, result.ExitCode)
	}
}

func TestVirtualBashEvalAcceptsOnlyBoundedVariableCopies(t *testing.T) {
	const scriptPath = "/data/data/com.termux/files/usr/bin/eval-copy.sh"
	script := []byte(`#!/system/bin/bash
SOURCE=35
output_name=TARGET
input_name=SOURCE
eval "$output_name"=\"\$\{"$input_name":-\}\"
printf '%s\n' "$TARGET"
`)
	result := RunVirtualProcess(VirtualSubprocessRequest{
		Executable: scriptPath, Arguments: []string{scriptPath}, Filesystem: testVirtualFiles{scriptPath: script},
	})
	if result.ExitCode != 0 || string(result.Stdout) != "35\n" || len(result.Stderr) != 0 {
		t.Fatalf("bounded eval assignment = stdout %q stderr %q exit %d", result.Stdout, result.Stderr, result.ExitCode)
	}
	for _, command := range []string{"eval echo unsafe", "eval 'TARGET=35; echo unsafe'"} {
		unsafe := RunVirtualProcess(VirtualSubprocessRequest{
			Executable: scriptPath, Arguments: []string{scriptPath},
			Filesystem: testVirtualFiles{scriptPath: []byte("#!/system/bin/bash\n" + command + "\n")},
		})
		if unsafe.ExitCode != 2 || !strings.Contains(string(unsafe.Stderr), "eval:") {
			t.Errorf("unsafe eval %q = stderr %q exit %d", command, unsafe.Stderr, unsafe.ExitCode)
		}
	}
}

func TestVirtualBashUpdateAlternativesRejectsOtherModesAndUntrustedPaths(t *testing.T) {
	const scriptPath = "/data/data/com.termux/files/usr/var/lib/dpkg/info/nano.postinst"
	for _, command := range []string{
		"update-alternatives --remove editor /data/data/com.termux/files/usr/bin/nano",
		"update-alternatives --install /data/data/com.termux/files/usr/bin/editor ../editor /data/data/com.termux/files/usr/bin/nano 20",
		"update-alternatives --install relative/editor editor /data/data/com.termux/files/usr/bin/nano 20",
		"update-alternatives --install /data/data/com.termux/files/usr/bin/editor editor /data/data/com.termux/files/usr/bin/nano 999999999999",
	} {
		t.Run(command, func(t *testing.T) {
			files := &testVirtualAlternativeFiles{testVirtualFiles: testVirtualFiles{
				scriptPath: []byte("#!/system/bin/bash\n" + command + "\n"),
			}}
			result := RunVirtualProcess(VirtualSubprocessRequest{
				Executable: scriptPath, Arguments: []string{scriptPath}, Filesystem: files,
			})
			if result.ExitCode != 2 || len(files.installs) != 0 || !strings.Contains(string(result.Stderr), "update-alternatives:") {
				t.Fatalf("invalid alternative command = exit %d stderr %q installs %+v", result.ExitCode, result.Stderr, files.installs)
			}
		})
	}
}

func TestVirtualBashCDValidatesGuestDirectoriesAndRestoresSubshellCWD(t *testing.T) {
	const scriptPath = "/data/data/com.termux/files/usr/bin/cd.sh"
	const workDir = "/data/data/com.termux/files/usr"
	const child = workDir + "/child"
	const rootFile = workDir + "/root.postinst"
	const childFile = child + "/child.postinst"
	files := &testVirtualWorkingDirFiles{
		testVirtualOwnerExecuteFiles: testVirtualOwnerExecuteFiles{testVirtualFiles: testVirtualFiles{
			scriptPath: []byte("#!/system/bin/bash\n(cd child; chmod u+x child.postinst)\nchmod u+x root.postinst\n"),
			rootFile:   []byte("root"), childFile: []byte("child"),
		}},
		directories: map[string]bool{workDir: true, child: true},
	}
	result := RunVirtualProcess(VirtualSubprocessRequest{
		Executable: scriptPath, Arguments: []string{scriptPath}, WorkingDirectory: workDir,
		Filesystem: files,
	})
	if result.ExitCode != 0 || len(result.Stderr) != 0 ||
		strings.Join(files.chmodmed, "\n") != childFile+"\n"+rootFile {
		t.Fatalf("cd/subshell result = stdout %q stderr %q exit %d; paths=%q", result.Stdout, result.Stderr, result.ExitCode, files.chmodmed)
	}
	files.chmodmed = nil
	files.testVirtualFiles[scriptPath] = []byte("#!/system/bin/bash\n(cd child; exit 23)\nchmod u+x root.postinst\n")
	exitedSubshell := RunVirtualProcess(VirtualSubprocessRequest{
		Executable: scriptPath, Arguments: []string{scriptPath}, WorkingDirectory: workDir,
		Filesystem: files,
	})
	if exitedSubshell.ExitCode != 0 || len(exitedSubshell.Stderr) != 0 ||
		strings.Join(files.chmodmed, "\n") != rootFile {
		t.Fatalf("subshell exit leaked flow or cwd: stdout=%q stderr=%q exit=%d paths=%q",
			exitedSubshell.Stdout, exitedSubshell.Stderr, exitedSubshell.ExitCode, files.chmodmed)
	}

	for _, target := range []string{"missing", "root.postinst", "/system"} {
		files.chmodmed = nil
		files.testVirtualFiles[scriptPath] = []byte("#!/system/bin/bash\ncd " + target + "\nchmod u+x root.postinst\n")
		failed := RunVirtualProcess(VirtualSubprocessRequest{
			Executable: scriptPath, Arguments: []string{scriptPath}, WorkingDirectory: workDir,
			Filesystem: files,
		})
		if failed.ExitCode != 0 || !strings.Contains(string(failed.Stderr), "cd: ") ||
			strings.Join(files.chmodmed, "\n") != rootFile {
			t.Errorf("cd %q changed cwd or failed to continue safely: stdout=%q stderr=%q exit=%d paths=%q",
				target, failed.Stdout, failed.Stderr, failed.ExitCode, files.chmodmed)
		}
	}
}

func TestVirtualBashExecutesOnlyExecutableGuestSHChildrenWithIsolatedProcessState(t *testing.T) {
	const scriptPath = "/data/data/com.termux/files/usr/bin/parent.sh"
	const childPath = "/data/data/com.termux/files/usr/var/lib/dpkg/info/child.postinst"
	const workDir = "/data/data/com.termux/files/usr"
	const childDir = workDir + "/sub"
	const childFile = childDir + "/child.postinst"
	const parentFile = workDir + "/parent.postinst"
	childScript := "#!/data/data/com.termux/files/usr/bin/sh\nVALUE=child\ncd sub\n" +
		"chmod u+x child.postinst\nif [ -x child.postinst ]; then echo executable; fi\nid -u\nprintf '%s|%s\\n' \"$1\" \"$VALUE\"\n"
	files := &testVirtualWorkingDirFiles{
		testVirtualOwnerExecuteFiles: testVirtualOwnerExecuteFiles{testVirtualFiles: testVirtualFiles{
			scriptPath: []byte("#!/system/bin/bash\n" + childPath + " configure\n"),
			childPath:  []byte(childScript), childFile: []byte("child"), parentFile: []byte("parent"),
		}},
		directories: map[string]bool{workDir: true, childDir: true},
		executable:  map[string]bool{},
	}
	withoutExecute := RunVirtualProcess(VirtualSubprocessRequest{
		Executable: scriptPath, Arguments: []string{scriptPath}, WorkingDirectory: workDir,
		GuestUID: 10000, Environment: []string{"VALUE=parent"}, Filesystem: files,
	})
	if withoutExecute.ExitCode != 126 || len(withoutExecute.Stdout) != 0 ||
		!strings.Contains(string(withoutExecute.Stderr), "permission denied") {
		t.Fatalf("non-executable guest script = stdout %q stderr %q exit %d", withoutExecute.Stdout, withoutExecute.Stderr, withoutExecute.ExitCode)
	}
	files.chmodmed = nil
	files.testVirtualFiles[scriptPath] = []byte("#!/system/bin/bash\nchmod u+x " + childPath + "\n" +
		childPath + " configure\nchmod u+x parent.postinst\nprintf '%s\\n' \"$VALUE\"\n")
	result := RunVirtualProcess(VirtualSubprocessRequest{
		Executable: scriptPath, Arguments: []string{scriptPath}, WorkingDirectory: workDir,
		GuestUID: 10000, Environment: []string{"VALUE=parent"}, Filesystem: files,
	})
	if result.ExitCode != 0 || string(result.Stdout) != "executable\n10000\nconfigure|child\nparent\n" || len(result.Stderr) != 0 {
		t.Fatalf("guest child result = stdout %q stderr %q exit %d", result.Stdout, result.Stderr, result.ExitCode)
	}
	wantPaths := []string{childPath, childFile, parentFile}
	if strings.Join(files.chmodmed, "\n") != strings.Join(wantPaths, "\n") {
		t.Fatalf("child did not inherit shared ROM or leaked cwd: chmod paths %q, want %q", files.chmodmed, wantPaths)
	}
}

func TestVirtualBashGuestShellScriptExecutionStopsAtDepthLimit(t *testing.T) {
	const scriptPath = "/data/data/com.termux/files/usr/bin/recurse.postinst"
	const parentPath = "/data/data/com.termux/files/usr/bin/parent.sh"
	source := []byte("#!/data/data/com.termux/files/usr/bin/sh\n" +
		scriptPath + " configure || exit $?\n" +
		"echo false-success\n")
	files := &testVirtualWorkingDirFiles{
		testVirtualOwnerExecuteFiles: testVirtualOwnerExecuteFiles{testVirtualFiles: testVirtualFiles{
			parentPath: []byte("#!/system/bin/bash\n" + scriptPath + " configure || exit $?\n" + "echo false-success\n"),
			scriptPath: source,
		}},
		executable: map[string]bool{scriptPath: true},
	}
	result := RunVirtualProcess(VirtualSubprocessRequest{
		Executable: parentPath, Arguments: []string{parentPath}, Filesystem: files,
	})
	if result.ExitCode != 124 || len(result.Stdout) != 0 || !strings.Contains(string(result.Stderr), "nested guest shell depth exceeds") {
		t.Fatalf("guest script depth result = stdout %q stderr %q exit %d", result.Stdout, result.Stderr, result.ExitCode)
	}
}

func TestVirtualBashGuestShellChildRejectsOversizedSourceBeforeParsing(t *testing.T) {
	const parentPath = "/data/data/com.termux/files/usr/bin/parent.sh"
	const childPath = "/data/data/com.termux/files/usr/bin/large.postinst"
	files := &testVirtualOversizedScriptFiles{
		testVirtualWorkingDirFiles: testVirtualWorkingDirFiles{
			testVirtualOwnerExecuteFiles: testVirtualOwnerExecuteFiles{testVirtualFiles: testVirtualFiles{
				parentPath: []byte("#!/system/bin/bash\n" + childPath + " configure || exit $?\necho false-success\n"),
				childPath:  []byte("#!/data/data/com.termux/files/usr/bin/sh\n"),
			}},
			executable: map[string]bool{childPath: true},
		},
		oversizedPath: childPath,
	}
	result := RunVirtualProcess(VirtualSubprocessRequest{
		Executable: parentPath, Arguments: []string{parentPath}, Filesystem: files,
	})
	if result.ExitCode != 2 || len(result.Stdout) != 0 || !strings.Contains(string(result.Stderr), "script exceeds") {
		t.Fatalf("oversized guest child = stdout %q stderr %q exit %d", result.Stdout, result.Stderr, result.ExitCode)
	}
}

func TestVirtualBashPATHFindsROMELFAndStopsWithoutNativeOrHostDispatch(t *testing.T) {
	const parentPath = "/data/data/com.termux/files/usr/bin/parent.sh"
	const binaryPath = "/data/data/com.termux/files/usr/bin/update-alternatives"
	parent := []byte("#!/system/bin/bash\nupdate-alternatives --install link name target 20 || exit $?\necho false-success\n")
	files := &testVirtualWorkingDirFiles{
		testVirtualOwnerExecuteFiles: testVirtualOwnerExecuteFiles{testVirtualFiles: testVirtualFiles{
			parentPath: parent, binaryPath: {0x7f, 'E', 'L', 'F', 2, 1, 1},
		}},
		executable: map[string]bool{binaryPath: true},
	}
	result := RunVirtualProcess(VirtualSubprocessRequest{
		Executable: parentPath, Arguments: []string{parentPath},
		Environment: []string{"PATH=/data/data/com.termux/files/usr/bin:/system/bin"},
		Filesystem:  files,
	})
	if result.ExitCode != 126 || len(result.Stdout) != 0 ||
		!strings.Contains(string(result.Stderr), binaryPath+": guest ELF execution is not implemented") ||
		len(result.Dispatched) != 0 {
		t.Fatalf("PATH ELF result = stdout %q stderr %q exit %d trace %+v",
			result.Stdout, result.Stderr, result.ExitCode, result.Dispatched)
	}

	outside := RunVirtualProcess(VirtualSubprocessRequest{
		Executable: parentPath, Arguments: []string{parentPath},
		Environment: []string{"PATH=/system/bin:/vendor/bin"},
		Filesystem:  files,
	})
	if outside.ExitCode != 127 || !strings.Contains(string(outside.Stderr), "update-alternatives: command not found") {
		t.Fatalf("PATH escaped ROM confinement: stderr %q exit %d", outside.Stderr, outside.ExitCode)
	}
	bounded := RunVirtualProcess(VirtualSubprocessRequest{
		Executable: parentPath, Arguments: []string{parentPath},
		Environment: []string{"PATH=" + strings.Repeat("/data/data/com.termux/files/usr/bin:", maxVirtualShellPATHEntries)},
		Filesystem:  files,
	})
	if bounded.ExitCode != 124 || len(bounded.Stdout) != 0 || !strings.Contains(string(bounded.Stderr), "PATH exceeds") {
		t.Fatalf("oversized PATH = stdout %q stderr %q exit %d", bounded.Stdout, bounded.Stderr, bounded.ExitCode)
	}
}

func TestVirtualBashFilesystemAppletsFallBackToGuestELFsWithoutGoCapabilities(t *testing.T) {
	const scriptPath = "/data/data/com.termux/files/usr/bin/parent.sh"
	for _, tc := range []struct {
		name       string
		command    string
		binaryPath string
		searchPath string
	}{
		{name: "mkdir", command: "mkdir -p /data/data/com.termux/files/usr/lib", binaryPath: "/data/data/com.termux/files/usr/bin/mkdir", searchPath: "/data/data/com.termux/files/usr/bin"},
		{name: "rm", command: "rm -f /data/data/com.termux/files/usr/lib/preload.so", binaryPath: "/data/data/com.termux/files/usr/bin/rm", searchPath: "/data/data/com.termux/files/usr/bin"},
		{name: "cp", command: "cp -a /data/data/com.termux/files/usr/lib/a /data/data/com.termux/files/usr/lib/b", binaryPath: "/data/data/com.termux/files/usr/bin/cp", searchPath: "/data/data/com.termux/files/usr/bin"},
		{name: "getprop", command: "getprop ro.build.version.sdk", binaryPath: "/data/data/com.termux/files/usr/bin/getprop", searchPath: "/data/data/com.termux/files/usr/bin"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			parent := []byte("#!/system/bin/bash\n" + tc.command + " || exit $?\necho false-success\n")
			files := &testVirtualWorkingDirFiles{
				testVirtualOwnerExecuteFiles: testVirtualOwnerExecuteFiles{testVirtualFiles: testVirtualFiles{
					scriptPath: parent, tc.binaryPath: {0x7f, 'E', 'L', 'F', 2, 1, 1},
				}},
				executable: map[string]bool{tc.binaryPath: true},
			}
			result := RunVirtualProcess(VirtualSubprocessRequest{
				Executable: scriptPath, Arguments: []string{scriptPath},
				Environment: []string{"PATH=" + tc.searchPath}, Filesystem: files,
			})
			if result.ExitCode != 126 || len(result.Stdout) != 0 || len(result.Dispatched) != 0 ||
				!strings.Contains(string(result.Stderr), tc.binaryPath+": guest ELF execution is not implemented") {
				t.Fatalf("guest ELF fallback = stdout %q stderr %q exit %d trace %+v",
					result.Stdout, result.Stderr, result.ExitCode, result.Dispatched)
			}
		})
	}
}

func TestVirtualBashTracePathStopsChangingAfterTraceLimit(t *testing.T) {
	const scriptPath = "/data/data/com.termux/files/usr/bin/mkdir-many.sh"
	const directory = "/data/data/com.termux/files/usr/lib"
	var script strings.Builder
	script.WriteString("#!/system/bin/bash\n")
	for index := 0; index < maxVirtualShellTraceEntries+2; index++ {
		script.WriteString("mkdir -p ")
		script.WriteString(directory)
		script.WriteString("/d")
		script.WriteString(strconv.Itoa(index))
		script.WriteByte('\n')
	}
	files := &testVirtualGuestMutationFiles{testVirtualFiles: testVirtualFiles{scriptPath: []byte(script.String())}}
	result := RunVirtualProcess(VirtualSubprocessRequest{
		Executable: scriptPath, Arguments: []string{scriptPath}, Filesystem: files,
	})
	if result.ExitCode != 0 || len(result.Dispatched) != maxVirtualShellTraceEntries {
		t.Fatalf("bounded dispatch trace has %d entries at exit %d, want %d", len(result.Dispatched),
			result.ExitCode, maxVirtualShellTraceEntries)
	}
	want := directory + "/d" + strconv.Itoa(maxVirtualShellTraceEntries-1)
	if got := result.Dispatched[len(result.Dispatched)-1].Path; got != want {
		t.Fatalf("last path at trace limit = %q, want %q", got, want)
	}
}

func TestVirtualBashDpkgVersionPipelineUsesGuestStatusAndGoBuiltins(t *testing.T) {
	const scriptPath = "/data/data/com.termux/files/usr/bin/version.sh"
	const prefix = "/data/data/com.termux/files/usr"
	const statusPath = prefix + "/var/lib/dpkg/status"
	status := []byte("Package: unrelated\nVersion: 99.0-1\nArchitecture: all\nStatus: install ok installed\n\n" +
		"Package: dpkg\nVersion: 1:1.22.6-1\nArchitecture: aarch64\nStatus: install ok installed\n\n")
	script := []byte("#!/system/bin/bash\n" +
		"version=\"$(dpkg --version | head -n 1 | sed -E 's/.*version ([^ ]+) .*/\\1/')\"\n" +
		"printf '%s\\n' \"$version\"\n")
	filesystem := testVirtualFiles{scriptPath: script, statusPath: status}
	result := RunVirtualProcess(VirtualSubprocessRequest{
		Executable: scriptPath, Arguments: []string{scriptPath},
		Environment: []string{"TERMUX_PREFIX=" + prefix}, Filesystem: filesystem,
	})
	if result.ExitCode != 0 || string(result.Stdout) != "1.22.6\n" || len(result.Stderr) != 0 {
		t.Fatalf("dpkg version pipeline = stdout %q stderr %q exit %d", result.Stdout, result.Stderr, result.ExitCode)
	}
	want := []VirtualShellCommandTrace{
		{Name: "dpkg", Options: []string{"--version"}},
		{Name: "head", Options: []string{"-n"}},
		{Name: "sed", Options: []string{"-E"}},
	}
	if len(result.Dispatched) != len(want) {
		t.Fatalf("pipeline trace = %+v, want %+v", result.Dispatched, want)
	}
	for index := range want {
		if result.Dispatched[index].Name != want[index].Name ||
			strings.Join(result.Dispatched[index].Options, ",") != strings.Join(want[index].Options, ",") {
			t.Fatalf("pipeline trace = %+v, want %+v", result.Dispatched, want)
		}
	}
}

func TestVirtualBashPipelineEnforcesStageLimitBeforeDispatch(t *testing.T) {
	command := strings.TrimSpace(strings.Repeat("echo x | ", maxVirtualShellPipelineStages) + "echo x")
	result := RunVirtualProcess(VirtualSubprocessRequest{
		Executable: "/system/bin/bash", Arguments: []string{"bash", "-c", command},
	})
	if result.ExitCode != 124 || !strings.Contains(string(result.Stderr), "pipeline exceeds") ||
		len(result.Dispatched) != 0 {
		t.Fatalf("oversized pipeline = stderr %q exit %d trace %+v", result.Stderr, result.ExitCode, result.Dispatched)
	}
}

func TestVirtualBashRejectsOversizedSourceBeforeParsingOrConvertingFile(t *testing.T) {
	const scriptPath = "/data/data/com.termux/files/usr/bin/large.sh"
	largeScript := append([]byte("#!/system/bin/bash\n"), bytes.Repeat([]byte{'#'}, MaxVirtualShellSourceBytes)...)
	fileResult := RunVirtualProcess(VirtualSubprocessRequest{
		Executable: scriptPath, Arguments: []string{scriptPath},
		Filesystem: testVirtualFiles{scriptPath: largeScript},
	})
	if fileResult.ExitCode != 2 || !strings.Contains(string(fileResult.Stderr), "script exceeds") {
		t.Fatalf("oversized file source = stderr %q exit %d", fileResult.Stderr, fileResult.ExitCode)
	}
}
