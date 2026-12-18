#!/usr/bin/env bash
# Trial only: runs the bodies of a package's tests on the process's first thread.
set -euo pipefail
cd "$1"; pkg=$(sed -nE 's/^package ([a-z]+).*/\1/p' gpu_test.go studio_gpu_test.go ui_test.go 2>/dev/null | head -1 || true)
perl -pi -e 's/\*testing\.T\b/*mt/g; s/^func Test(\w+)\(t \*mt\)/func mainTest$1(t *mt)/; s/portraittest\.Game\(t\)/portraittest.Game(t.T)/g' *_test.go
for f in *_test.go; do grep -qE 'testing\.' "$f" || perl -ni -e 'print unless /^\s*"testing"$/' "$f"; perl -0pi -e 's/^import "testing"\n//m unless /testing\./' "$f"; done
{
echo "package $pkg"
cat <<'G'
import ("os";"runtime";"testing")
type stop struct{}
type mt struct{ *testing.T; cleanups []func() }
func (t *mt) Fatal(a ...any) { t.Helper(); t.Error(a...); panic(stop{}) }
func (t *mt) Fatalf(f string, a ...any) { t.Helper(); t.Errorf(f, a...); panic(stop{}) }
func (t *mt) FailNow() { t.Fail(); panic(stop{}) }
func (t *mt) Skip(a ...any) { t.Log(append([]any{"SKIPPED"}, a...)...); panic(stop{}) }
func (t *mt) Skipf(f string, a ...any) { t.Logf("SKIPPED "+f, a...); panic(stop{}) }
func (t *mt) Cleanup(f func()) { t.cleanups = append(t.cleanups, f) }
func (t *mt) Run(name string, f func(*mt)) bool { t.Log("subtest", name); body(t.T, f); return !t.Failed() }
func body(t *testing.T, f func(*mt)) {
	m := &mt{T: t}
	defer func() {
		r := recover()
		for i := len(m.cleanups) - 1; i >= 0; i-- { m.cleanups[i]() }
		if _, ok := r.(stop); r != nil && !ok { panic(r) }
	}()
	f(m)
}
var queue = make(chan func())
func init() { runtime.LockOSThread() }
func TestMain(m *testing.M) { go func() { os.Exit(m.Run()) }(); for f := range queue { f() } }
func onMain(t *testing.T, f func(*mt)) { done := make(chan bool, 1); queue <- func() { body(t, f); done <- true }; <-done }
G
grep -hoE '^func mainTest\w+' *_test.go | sed -E 's/^func mainTest(\w+)/func Test\1(t *testing.T) { onMain(t, mainTest\1) }/'
} > shim_test.go
