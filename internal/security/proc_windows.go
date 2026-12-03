//go:build windows

package security

import (
	"context"
	"os/exec"
	"syscall"
	"unsafe"
)

var (
	modKernel32               = syscall.NewLazyDLL("kernel32.dll")
	procCreateJobObjectW      = modKernel32.NewProc("CreateJobObjectW")
	procSetInformationJobObj  = modKernel32.NewProc("SetInformationJobObject")
	procAssignProcessToJobObj = modKernel32.NewProc("AssignProcessToJobObject")
)

const (
	jobObjectExtendedLimitInformation = 9
	jobObjectLimitKillOnJobClose      = 0x00002000
	processAllAccess                  = 0x001F0FFF
)

type jobBasicLimitInfo struct {
	PerProcessUserTimeLimit int64
	PerJobUserTimeLimit     int64
	LimitFlags              uint32
	_                       uint32
	MinimumWorkingSetSize   uintptr
	MaximumWorkingSetSize   uintptr
	ActiveProcessLimit      uint32
	_                       uint32
	Affinity                uintptr
	PriorityClass           uint32
	SchedulingClass         uint32
}

type jobExtendedLimitInfo struct {
	BasicLimitInformation jobBasicLimitInfo
	IoInfo                [6]uint64
	ProcessMemoryLimit    uintptr
	JobMemoryLimit        uintptr
	PeakProcessMemoryUsed uintptr
	PeakJobMemoryUsed     uintptr
}

// RunCmdIsolated executes cmd bound to a Windows Job Object so all child processes
// terminate immediately when the job handle closes on timeout or completion.
func RunCmdIsolated(ctx context.Context, cmd *exec.Cmd) error {
	jobHandle, _, _ := procCreateJobObjectW.Call(0, 0)
	jobClosed := false
	closeJob := func() {
		if jobHandle != 0 && !jobClosed {
			jobClosed = true
			_ = syscall.CloseHandle(syscall.Handle(jobHandle))
		}
	}
	if jobHandle != 0 {
		info := jobExtendedLimitInfo{
			BasicLimitInformation: jobBasicLimitInfo{LimitFlags: jobObjectLimitKillOnJobClose},
		}
		_, _, _ = procSetInformationJobObj.Call(
			jobHandle,
			jobObjectExtendedLimitInformation,
			uintptr(unsafe.Pointer(&info)),
			unsafe.Sizeof(info),
		)
		defer closeJob()
	}

	if err := cmd.Start(); err != nil {
		return err
	}

	if jobHandle != 0 && cmd.Process != nil {
		if procH, err := syscall.OpenProcess(processAllAccess, false, uint32(cmd.Process.Pid)); err == nil {
			_, _, _ = procAssignProcessToJobObj.Call(jobHandle, uintptr(procH))
			_ = syscall.CloseHandle(procH)
		}
	}

	waitCh := make(chan error, 1)
	go func() {
		waitCh <- cmd.Wait()
	}()

	select {
	case err := <-waitCh:
		return err
	case <-ctx.Done():
		closeJob()
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		<-waitCh
		return ctx.Err()
	}
}
