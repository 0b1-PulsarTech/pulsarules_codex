//go:build !unix && !windows

package process

import "os/exec"

func KillGroupOnCancel(_ *exec.Cmd) {}

func Detach(_ *exec.Cmd) {}

func killTree(_ *exec.Cmd) {}
