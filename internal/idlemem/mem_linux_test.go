//go:build !android

package main

import (
	"io"
	"os"
	"os/exec"
	"slices"
	"testing"
)

func TestLinuxUsage(t *testing.T) {
	if os.Getenv("IDLEMEM_TEST_CHILD") == "1" {
		_, _ = io.Copy(io.Discard, os.Stdin)
		return
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestLinuxUsage$")
	cmd.Env = append(os.Environ(), "IDLEMEM_TEST_CHILD=1")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		stdin.Close()
		cmd.Wait()
	})

	pid := os.Getpid()
	if children := descendants(pid); !slices.Contains(children, cmd.Process.Pid) {
		t.Errorf("descendants(%d) = %v, missing child %d", pid, children, cmd.Process.Pid)
	}
	pss, err := pssOf(pid)
	if err != nil || pss == 0 {
		t.Fatalf("pssOf(%d) = %d, %v", pid, pss, err)
	}
	app, total, procs, err := usage(pid, before())
	if err != nil {
		t.Fatal(err)
	}
	if app == 0 || total < app || len(procs) == 0 || procs[0] != pid || !slices.Contains(procs, cmd.Process.Pid) {
		t.Errorf("usage(%d) = app %d, total %d, processes %v", pid, app, total, procs)
	}
	if _, err := pssOf(-1); err == nil {
		t.Error("pssOf(-1) succeeded")
	}
	if _, _, _, err := usage(-1, before()); err == nil {
		t.Error("usage(-1) succeeded")
	}
}
