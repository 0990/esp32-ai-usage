//go:build !windows

package main

import "os/exec"

func hideAntigravityConsole(*exec.Cmd) {}
