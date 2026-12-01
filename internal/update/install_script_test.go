package update

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// installFixture runs install.sh with a stub curl that serves files from a
// directory, so the script never reaches the network.
type installFixture struct {
	t       *testing.T
	serve   string // files the stub curl serves, by name
	install string
	asset   string
}

func newInstallFixture(t *testing.T) *installFixture {
	t.Helper()
	arch := map[string]string{"amd64": "x86_64", "arm64": "aarch64"}[runtime.GOARCH]
	if arch == "" || runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("install.sh supports linux and darwin on amd64 and arm64")
	}
	return &installFixture{t: t, serve: t.TempDir(), install: filepath.Join(t.TempDir(), "bin"), asset: "tidecontacts-" + runtime.GOOS + "-" + arch}
}

// release publishes a tarball holding binaryBody and a SHA256SUMS listing sum
// (the real digest when sum is empty).
func (f *installFixture) release(binaryBody, sum string, withSums bool) {
	f.t.Helper()
	archive := filepath.Join(f.serve, f.asset+".tar.gz")
	out, err := os.Create(archive)
	if err != nil {
		f.t.Fatal(err)
	}
	gz := gzip.NewWriter(out)
	tw := tar.NewWriter(gz)
	_ = tw.WriteHeader(&tar.Header{Name: f.asset, Mode: 0o755, Size: int64(len(binaryBody)), Typeflag: tar.TypeReg})
	_, _ = tw.Write([]byte(binaryBody))
	_ = tw.Close()
	_ = gz.Close()
	_ = out.Close()
	if !withSums {
		return
	}
	if sum == "" {
		raw, _ := os.ReadFile(archive)
		h := sha256.Sum256(raw)
		sum = hex.EncodeToString(h[:])
	}
	if err := os.WriteFile(filepath.Join(f.serve, "SHA256SUMS"), []byte(sum+"  "+f.asset+".tar.gz\n"), 0o644); err != nil {
		f.t.Fatal(err)
	}
}

func (f *installFixture) run() (string, error) {
	f.t.Helper()
	bin := f.t.TempDir()
	stub := "#!/bin/sh\nout=\"\"\nwhile [ $# -gt 0 ]; do case \"$1\" in -o) out=\"$2\"; shift 2 ;; -*) shift ;; *) url=\"$1\"; shift ;; esac; done\n" +
		"src=\"" + f.serve + "/$(basename \"$url\")\"\n[ -f \"$src\" ] || exit 22\ncp \"$src\" \"$out\"\n"
	if err := os.WriteFile(filepath.Join(bin, "curl"), []byte(stub), 0o755); err != nil {
		f.t.Fatal(err)
	}
	cmd := exec.Command("sh", "../../install.sh")
	cmd.Env = append(os.Environ(), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"), "INSTALL_DIR="+f.install, "HOME="+f.t.TempDir())
	out, err := cmd.CombinedOutput()
	return string(out), err
}

const goodBinary = "#!/bin/sh\necho 'tidecontacts v1.2.3'\n"

func TestInstallScriptInstallsOnlyAVerifiedWorkingRelease(t *testing.T) {
	f := newInstallFixture(t)
	f.release(goodBinary, "", true)
	out, err := f.run()
	if err != nil || !strings.Contains(out, "Checksum verified") || !strings.Contains(out, "Installed tidecontacts v1.2.3") {
		t.Fatalf("install failed: %v\n%s", err, out)
	}
	if info, err := os.Stat(filepath.Join(f.install, "tidecontacts")); err != nil || info.Mode().Perm()&0o111 == 0 {
		t.Fatalf("binary not installed executable: %v", err)
	}
	if left, _ := filepath.Glob(filepath.Join(f.install, ".tidecontacts.tmp.*")); len(left) != 0 {
		t.Fatalf("staging file left behind: %v", left)
	}
}

func TestInstallScriptRefusesBadDownloadsAndLeavesTheOldBinary(t *testing.T) {
	for name, tc := range map[string]struct {
		body, sum string
		sums      bool
		want      string
	}{
		"checksum mismatch":   {goodBinary, strings.Repeat("0", 64), true, "Checksum mismatch"},
		"no SHA256SUMS":       {goodBinary, "", false, "SHA256SUMS"},
		"binary will not run": {"#!/bin/sh\nexit 1\n", "", true, "does not run"},
	} {
		t.Run(name, func(t *testing.T) {
			f := newInstallFixture(t)
			if err := os.MkdirAll(f.install, 0o755); err != nil {
				t.Fatal(err)
			}
			old := filepath.Join(f.install, "tidecontacts")
			if err := os.WriteFile(old, []byte("old"), 0o755); err != nil {
				t.Fatal(err)
			}
			f.release(tc.body, tc.sum, tc.sums)
			out, err := f.run()
			if err == nil || !strings.Contains(out, tc.want) {
				t.Fatalf("expected failure mentioning %q, got %v\n%s", tc.want, err, out)
			}
			if got, _ := os.ReadFile(old); string(got) != "old" {
				t.Fatalf("the existing binary was replaced: %q", got)
			}
		})
	}
}
