package core

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"syscall"
	"time"
)

// pipeWaitDelay bounds how long Wait waits for the output pipes after the
// process exited, in case something inherited them.
const pipeWaitDelay = 2 * time.Second

// killWait bounds the wait after SIGKILL.
const killWait = 2 * time.Second

// Exit describes how a process ended.
type Exit struct {
	// Status is human readable: "exit status 1", "signal: killed".
	Status string
	At     time.Time
}

// processSpec is how to run a binary.
type processSpec struct {
	Binary string
	Args   []string
	Dir    string
	Env    []string
	UID    uint32
	GID    uint32
	Stdout io.Writer
	Stderr io.Writer
}

// process is one run of a binary, watched by cmd.Wait in a goroutine.
type process struct {
	cmd  *exec.Cmd
	done chan struct{}
	exit Exit // written before done is closed
}

// startProcess starts spec in its own process group with the given
// credentials. Only stdin (/dev/null), stdout and stderr are inherited: Go
// opens every other descriptor close-on-exec.
func startProcess(spec processSpec, now func() time.Time, onExit func()) (*process, error) {
	cmd := exec.Command(spec.Binary, spec.Args...)
	cmd.Dir = spec.Dir
	cmd.Env = spec.Env
	cmd.Stdout = spec.Stdout
	cmd.Stderr = spec.Stderr
	cmd.WaitDelay = pipeWaitDelay
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid:    true,
		Credential: &syscall.Credential{Uid: spec.UID, Gid: spec.GID, Groups: []uint32{spec.GID}},
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start %s: %w", spec.Binary, err)
	}
	p := &process{cmd: cmd, done: make(chan struct{})}
	go func() {
		err := cmd.Wait()
		p.exit = Exit{Status: exitStatus(cmd, err), At: now()}
		onExit()
		close(p.done)
	}()
	return p, nil
}

func exitStatus(cmd *exec.Cmd, err error) string {
	if cmd.ProcessState != nil {
		return cmd.ProcessState.String()
	}
	if err != nil {
		return err.Error()
	}
	return "exited"
}

func (p *process) pid() int { return p.cmd.Process.Pid }

// stop sends SIGTERM to the process (never to anything else), waits up to
// grace for it to exit and then kills it.
func (p *process) stop(ctx context.Context, grace time.Duration) error {
	if err := p.signal(syscall.SIGTERM); err != nil {
		return err
	}
	timer := time.NewTimer(grace)
	defer timer.Stop()
	select {
	case <-p.done:
		return nil
	case <-ctx.Done():
	case <-timer.C:
	}
	if err := p.signal(syscall.SIGKILL); err != nil {
		return err
	}
	select {
	case <-p.done:
		return nil
	case <-time.After(killWait):
		return fmt.Errorf("pid %d did not exit after SIGKILL", p.pid())
	}
}

// signal delivers sig unless the process is already gone.
func (p *process) signal(sig os.Signal) error {
	err := p.cmd.Process.Signal(sig)
	if err == nil || errors.Is(err, os.ErrProcessDone) {
		return nil
	}
	return fmt.Errorf("signal pid %d: %w", p.pid(), err)
}
