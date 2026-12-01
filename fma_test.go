package faker

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"testing"
)

// JavaScript never fuses a multiply with an add, but Go may on arm64 (and
// other FMA architectures), which changes the last bit of floats and breaks
// the faker.js compatibility. Products that feed an addition are wrapped in
// float64(...), which forbids fusion. This test compiles the packages for
// arm64 and amd64 v3 and fails if a fused instruction appears anyway.
func TestNoFusedMultiplyAdd(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles the packages for arm64 and amd64/v3")
	}
	gobin := filepath.Join(runtime.GOROOT(), "bin", "go")
	if _, err := os.Stat(gobin); err != nil {
		if gobin, err = exec.LookPath("go"); err != nil {
			t.Skip("go command not found")
		}
	}
	// arm64 FMADDD & co.; amd64 with GOAMD64=v3 VFMADD231SD & co.
	fused := regexp.MustCompile(`\b(FN?M(ADD|SUB)[DS]|VFN?M(ADD|SUB)[0-9]*S[DS])\b.*`)
	for _, target := range [][]string{{"GOARCH=arm64"}, {"GOARCH=amd64", "GOAMD64=v3"}} {
		for _, pkg := range []string{".", "./internal/jsmath"} {
			cmd := exec.Command(gobin, "build", "-gcflags=-S", "-o", os.DevNull, pkg)
			cmd.Env = append(append(os.Environ(), "GOOS=linux", "CGO_ENABLED=0"), target...)
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("go build %s for %v: %v\n%s", pkg, target, err, out)
			}
			for _, m := range fused.FindAll(out, 10) {
				t.Errorf("%s %v: fused multiply-add: %s", pkg, target, m)
			}
		}
	}
}
