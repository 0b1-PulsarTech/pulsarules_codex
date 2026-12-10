//go:build windows

package process

import (
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

func MemoryCap(_ int64) CapStatus { return CapStatus{Enforced: true} }

func capArgs(name string, args []string, _ capSpec) (string, []string) { return name, args }

func newLimiter(execCmd *exec.Cmd, spec capSpec) limiter {
	job, err := createJob(spec.maxBytes)
	if err != nil {
		return limiter{
			attach:  func(*os.Process) error { return err },
			release: func() {},
		}
	}
	// The child starts suspended so it cannot spawn anything before it is in the job.
	execCmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_SUSPENDED}
	execCmd.Cancel = func() error {
		if killErr := windows.TerminateJobObject(job, 1); killErr != nil {
			return fmt.Errorf("terminate job: %w", killErr)
		}
		// A cancel racing the assignment finds the job empty and the child suspended.
		if killErr := execCmd.Process.Kill(); killErr != nil &&
			!errors.Is(killErr, os.ErrProcessDone) {
			return fmt.Errorf("kill process: %w", killErr)
		}
		return nil
	}
	return limiter{
		attach: func(proc *os.Process) error {
			if assignErr := assignJob(job, proc.Pid); assignErr != nil {
				return assignErr
			}
			return resumeMainThread(proc.Pid)
		},
		release: func() { _ = windows.CloseHandle(job) },
	}
}

func resumeMainThread(pid int) error {
	threadID, err := firstThread(pid)
	if err != nil {
		return err
	}
	thread, err := windows.OpenThread(windows.THREAD_SUSPEND_RESUME, false, threadID)
	if err != nil {
		return fmt.Errorf("open thread: %w", err)
	}
	defer func() { _ = windows.CloseHandle(thread) }()
	if _, err = windows.ResumeThread(thread); err != nil {
		return fmt.Errorf("resume thread: %w", err)
	}
	return nil
}

func firstThread(pid int) (uint32, error) {
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPTHREAD, 0)
	if err != nil {
		return 0, fmt.Errorf("snapshot threads: %w", err)
	}
	defer func() { _ = windows.CloseHandle(snapshot) }()
	var entry windows.ThreadEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	err = windows.Thread32First(snapshot, &entry)
	for ; err == nil; err = windows.Thread32Next(snapshot, &entry) {
		if int(entry.OwnerProcessID) == pid {
			return entry.ThreadID, nil
		}
	}
	return 0, fmt.Errorf("no thread found for process %d", pid)
}

func createJob(maxBytes int64) (windows.Handle, error) {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return 0, fmt.Errorf("create job object: %w", err)
	}
	var limits windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	limits.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if maxBytes > 0 {
		limits.BasicLimitInformation.LimitFlags |= windows.JOB_OBJECT_LIMIT_JOB_MEMORY
		limits.JobMemoryLimit = uintptr(maxBytes)
	}
	//nolint:gosec // G103: the Windows API takes the struct by raw pointer.
	_, err = windows.SetInformationJobObject(
		job, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&limits)), uint32(unsafe.Sizeof(limits)),
	)
	if err != nil {
		_ = windows.CloseHandle(job)
		return 0, fmt.Errorf("set job limits: %w", err)
	}
	return job, nil
}

func assignJob(job windows.Handle, pid int) error {
	if pid < 0 || pid > math.MaxUint32 {
		return fmt.Errorf("process id %d out of range", pid)
	}
	const access = windows.PROCESS_SET_QUOTA | windows.PROCESS_TERMINATE
	proc, err := windows.OpenProcess(access, false, uint32(pid))
	if err != nil {
		return fmt.Errorf("open process: %w", err)
	}
	defer func() { _ = windows.CloseHandle(proc) }()
	if assignErr := windows.AssignProcessToJobObject(job, proc); assignErr != nil {
		return fmt.Errorf("assign process to job: %w", assignErr)
	}
	return nil
}
