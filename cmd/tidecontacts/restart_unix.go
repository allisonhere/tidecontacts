//go:build !windows

package main

import (
	"os"
	"syscall"
)

// restart replaces this process with the freshly installed program, with the
// same arguments, once run has closed the database and the terminal.
func restart(path string) error {
	return syscall.Exec(path, append([]string{path}, os.Args[1:]...), os.Environ())
}
