package main

import "errors"

// The updater does not install on Windows, so nothing asks for a restart.
func restart(string) error { return errors.New("restart after update is not supported on Windows") }
