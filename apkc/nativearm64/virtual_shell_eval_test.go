package nativearm64

import (
	"bytes"
	"io/fs"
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

func (files *testVirtualWorkingDirFiles) Stat(path string) (VirtualPathInfo, error) {
	const root = "/data/data/com.termux/files/usr"
	if path == root || strings.HasPrefix(path, root+"/") {
		if files.directories[path] {
			return VirtualPathInfo{IsDir: true}, nil
		}
		if _, exists := files.testVirtualFiles[path]; exists {
			return VirtualPathInfo{IsExecutable: files.executable[path]}, nil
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
