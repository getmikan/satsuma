package core

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
	"github.com/getmikan/satsuma/daemon/internal/config"
	"github.com/getmikan/satsuma/daemon/internal/core/logs"
	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

const (
	validateTimeout = 30 * time.Second
	decryptTimeout  = 10 * time.Second
	// maxValidateOutput is the most of "citrus -t" output returned.
	maxValidateOutput = 64 << 10
	maxToolStderr     = 4 << 10
	// ageHeader opens an age-armored file; Citrus decrypts such a config.
	ageHeader = "-----BEGIN AGE ENCRYPTED FILE-----"
	// validatedName replaces the temporary path in the output.
	validatedName = "runtime.yaml"
)

// Tool runs the one-shot citrus commands: config checks and profile
// decryption, as the core's identity and with a deadline.
type Tool struct {
	layout   config.Layout
	ageKey   *config.AgeKeyStore
	redactor func() *logs.Redactor
}

// NewTool returns a tool over the layout's binary.
func NewTool(layout config.Layout, ageKey *config.AgeKeyStore, redactor func() *logs.Redactor) *Tool {
	return &Tool{layout: layout, ageKey: ageKey, redactor: redactor}
}

// IsAgeEncrypted reports whether content is an age-armored file.
func IsAgeEncrypted(content []byte) bool {
	return bytes.HasPrefix(content, []byte(ageHeader))
}

// Validate runs "citrus -t" on a runtime config. A config Citrus rejects is
// a result with OK false, not an error; an error means the check itself
// could not run.
func (t *Tool) Validate(ctx context.Context, runtime []byte) (result apiv1.ValidationResult, err error) {
	tmp, err := os.CreateTemp(t.layout.RunDir(), ".validate-*.yaml")
	if err != nil {
		return apiv1.ValidationResult{}, fmt.Errorf("create validation file: %w", err)
	}
	path := tmp.Name()
	defer func() { err = errors.Join(err, removeFile(path)) }()
	if _, err := tmp.Write(runtime); err != nil {
		return apiv1.ValidationResult{}, errors.Join(fmt.Errorf("write validation file: %w", err), tmp.Close())
	}
	if err := tmp.Close(); err != nil {
		return apiv1.ValidationResult{}, fmt.Errorf("close validation file: %w", err)
	}
	args := []string{"-t", "-d", t.layout.CitrusHome(), "-f", path}
	configured, err := t.ageKey.Configured()
	if err != nil {
		return apiv1.ValidationResult{}, err
	}
	if configured {
		args = append(args, "-age-secret-key-file", t.ageKey.Path())
	}
	return t.runCheck(ctx, args, path)
}

func (t *Tool) runCheck(ctx context.Context, args []string, path string) (apiv1.ValidationResult, error) {
	ctx, cancel := context.WithTimeout(ctx, validateTimeout)
	defer cancel()
	output := &limitedBuffer{limit: maxValidateOutput}
	cmd := t.command(ctx, args)
	cmd.Stdout, cmd.Stderr = output, output
	started := time.Now()
	runErr := cmd.Run()
	result := apiv1.ValidationResult{DurationMS: time.Since(started).Milliseconds()}
	var exitErr *exec.ExitError
	if runErr != nil && !errors.As(runErr, &exitErr) {
		return apiv1.ValidationResult{}, &SpawnError{Err: runErr}
	}
	text := strings.ReplaceAll(output.String(), path, validatedName)
	if ctx.Err() != nil {
		text += fmt.Sprintf("\nthe check did not finish in %s", validateTimeout)
	}
	result.OK = runErr == nil
	result.Output = t.redactor().Redact(text)
	return result, nil
}

// Decrypt returns the plaintext of an age-armored profile using the
// configured key; the key file path, never the key, is passed to citrus.
// Content that is not age-armored is returned as is.
func (t *Tool) Decrypt(ctx context.Context, content []byte) ([]byte, error) {
	if !IsAgeEncrypted(content) {
		return content, nil
	}
	configured, err := t.ageKey.Configured()
	if err != nil {
		return nil, err
	}
	if !configured {
		return nil, ErrAgeKeyMissing
	}
	ctx, cancel := context.WithTimeout(ctx, decryptTimeout)
	defer cancel()
	plain := &limitedBuffer{limit: apiv1.MaxProfileBytes}
	stderr := &limitedBuffer{limit: maxToolStderr}
	cmd := t.command(ctx, []string{"age", "decrypt", "@" + t.ageKey.Path(), "-", "-"})
	cmd.Stdin, cmd.Stdout, cmd.Stderr = bytes.NewReader(content), plain, stderr
	if err := cmd.Run(); err != nil {
		reason, _, _ := strings.Cut(strings.TrimSpace(stderr.String()), "\n")
		return nil, fmt.Errorf("decrypt profile: %w: %s", err, t.redactor().Redact(reason))
	}
	if plain.truncated {
		return nil, fmt.Errorf("decrypt profile: the plaintext exceeds %d bytes", apiv1.MaxProfileBytes)
	}
	return plain.Bytes(), nil
}

func (t *Tool) command(ctx context.Context, args []string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, t.layout.CitrusBin(), args...)
	cmd.Dir = t.layout.CitrusHome()
	cmd.Env = citrusEnv
	cmd.WaitDelay = pipeWaitDelay
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid:    true,
		Credential: &syscall.Credential{Uid: netengine.CoreUID, Gid: netengine.CoreGID, Groups: []uint32{netengine.CoreGID}},
	}
	return cmd
}

// limitedBuffer keeps the first limit bytes written and drops the rest.
type limitedBuffer struct {
	bytes.Buffer
	limit     int
	truncated bool
}

// Write keeps what fits and reports the whole of p as written, so the
// process is never stopped by a short write.
func (b *limitedBuffer) Write(p []byte) (int, error) {
	kept := p[:min(len(p), max(b.limit-b.Len(), 0))]
	if len(kept) < len(p) {
		b.truncated = true
	}
	if _, err := b.Buffer.Write(kept); err != nil {
		return 0, err
	}
	return len(p), nil
}
