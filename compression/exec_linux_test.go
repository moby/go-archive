package compression

import (
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/moby/sys/userns"
	"gotest.tools/v3/assert"
	is "gotest.tools/v3/assert/cmp"
	"gotest.tools/v3/skip"
)

// runLines runs a program with runDecompressor, and returns the lines that it
// prints.
func runLines(t *testing.T, name string, args ...string) []string {
	t.Helper()
	out, err := runDecompressor(t.Context(), strings.NewReader("input"), name, args...)
	assert.NilError(t, err)
	b, err := io.ReadAll(out)
	assert.NilError(t, err)
	assert.NilError(t, out.Close())
	return strings.Split(strings.TrimSpace(string(b)), "\n")
}

func TestRunDecompressorUnprivileged(t *testing.T) {
	skip.If(t, os.Getuid() != 0, "skipping test that requires root")
	skip.If(t, userns.RunningInUserNS(), "the user ID may not be mapped")

	out := runLines(t, "sh", "-c", `
id -u
id -G
grep CapEff /proc/self/status
readlink /proc/self/ns/ipc
readlink /proc/self/ns/net
readlink /proc/self/ns/pid
cat
`)
	assert.Assert(t, is.Len(out, 7))
	assert.Check(t, is.Equal(out[0], strconv.Itoa(unprivilegedID)))
	assert.Check(t, is.Equal(out[1], strconv.Itoa(unprivilegedID)))
	assert.Check(t, is.Equal(out[2], "CapEff:\t0000000000000000"))
	for i, ns := range []string{"ipc", "net", "pid"} {
		current, err := os.Readlink("/proc/self/ns/" + ns)
		assert.NilError(t, err)
		assert.Check(t, is.Regexp("^"+ns+":", out[3+i]))
		assert.Check(t, out[3+i] != current, "%s namespace is shared", ns)
	}
	assert.Check(t, is.Equal(out[6], "input"))
}

func TestRunDecompressorFallback(t *testing.T) {
	skip.If(t, os.Getuid() != 0, "skipping test that requires root")

	// Only root can access the program.
	dir := t.TempDir()
	assert.NilError(t, os.Chmod(dir, 0o700))
	name := filepath.Join(dir, "decompress")
	assert.NilError(t, os.WriteFile(name, []byte("#!/bin/sh\nid -u\ncat\n"), 0o755))

	assert.Check(t, is.DeepEqual(runLines(t, name), []string{"0", "input"}))
}
