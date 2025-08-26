package caddyeventstrigger

import (
    "bytes"
    "context"
    "errors"
    "fmt"
    "os"
    "os/exec"
    "path/filepath"
    "strings"
    "time"

    "github.com/caddyserver/caddy/v2"
    "github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
    "go.uber.org/zap"
)

// ExecHandler is an events handler that executes a command when an event occurs.
// Module ID: events.handlers.exec
//
// JSON example:
// {
//   "handler": "exec",
//   "command": ["/usr/local/bin/myscript", "--name", "{event.data.identifier}"],
//   "timeout": "30s",
//   "work_dir": "/tmp",
//   "env": { "FOO": "bar", "SUBJECT": "{event.data.identifier}" },
//   "abort_on_error": false
// }
//
// Caddyfile examples:
// events {
//   on cert_obtained exec /usr/local/bin/myscript --name {event.data.identifier}
//   on cert_obtained exec {
//     command /usr/local/bin/myscript --name {event.data.identifier}
//     timeout 30s
//     work_dir /tmp
//     env PUSH_URL https://example.com/api
//     abort_on_error false
//   }
// }
type ExecHandler struct {
    // Command to execute. Each element is one argv token; placeholders are expanded.
    Command []string `json:"command,omitempty"`

    // Optional shell to run the command through (e.g. "/bin/sh"). If set,
    // the Command tokens are joined with spaces and passed to: <shell> -c "..."
    Shell string `json:"shell,omitempty"`

    // Optional additional arguments to pass to the shell before "-c".
    // This avoids brittle heuristics on Command tokens starting with dashes.
    ShellArgs []string `json:"shell_args,omitempty"`

    // Maximum execution time. If exceeded, the process is killed.
    Timeout caddy.Duration `json:"timeout,omitempty"`

    // Working directory for the command.
    WorkDir string `json:"work_dir,omitempty"`

    // Additional environment variables. Values support placeholders.
    Env map[string]string `json:"env,omitempty"`

    // If true, return caddy.ErrEventAborted when the command fails or times out.
    AbortOnError bool `json:"abort_on_error,omitempty"`
}

func init() {
    caddy.RegisterModule(ExecHandler{})
}

// CaddyModule returns the Caddy module information.
func (ExecHandler) CaddyModule() caddy.ModuleInfo {
    return caddy.ModuleInfo{
        ID:  "events.handlers.exec",
        New: func() caddy.Module { return new(ExecHandler) },
    }
}

// Handle executes the configured command when an event occurs.
func (h *ExecHandler) Handle(ctx context.Context, e caddy.Event) error {
    logger := caddy.Log().Named("events.handlers.exec")

    // Basic validation of configuration
    if len(h.Command) == 0 && h.Shell == "" {
        logger.Error("no command or shell configured; handler is a no-op")
        return nil
    }

    // Obtain replacer from context. Events app ensures it's present.
    var repl *caddy.Replacer
    if r, ok := ctx.Value(caddy.ReplacerCtxKey).(*caddy.Replacer); ok && r != nil {
        repl = r
    } else {
        repl = caddy.NewReplacer()
    }

    // Ensure common event keys are available for replacement.
    // Note: caddyevents already maps these, but this is safe.
    repl.Map(func(key string) (any, bool) {
        switch key {
        case "event.name":
            return e.Name(), true
        case "event.id":
            return e.ID(), true
        case "event.time":
            return e.Timestamp(), true
        case "event.data":
            return e.Data, true
        }
        if strings.HasPrefix(key, "event.data.") {
            k := strings.TrimPrefix(key, "event.data.")
            if val, ok := e.Data[k]; ok {
                return val, true
            }
        }
        return nil, false
    })

    // Expand env with placeholders and validate keys
    env := os.Environ()
    if len(h.Env) > 0 {
        for k, v := range h.Env {
            if !isValidEnvKey(k) {
                logger.Warn("invalid environment variable name; skipping", zap.String("key", k))
                continue
            }
            env = append(env, fmt.Sprintf("%s=%s", k, repl.ReplaceAll(v, "")))
        }
    }

    // Prepare execution context (handles timeout/cancellation)
    execCtx := ctx
    var cancel context.CancelFunc
    if h.Timeout > 0 {
        execCtx, cancel = context.WithTimeout(ctx, time.Duration(h.Timeout))
        defer cancel()
    }

    // Build command and args
    var cmd *exec.Cmd
    if h.Shell != "" {
        // Join tokens for shell -c
        tokens := sanitizeTokens(expandTokens(repl, h.Command))
        if len(tokens) == 0 {
            logger.Warn("shell specified but no command tokens; skipping")
            return nil
        }
        joined := strings.Join(tokens, " ")
        shellArgs := append([]string{}, h.ShellArgs...)
        shellArgs = append(shellArgs, "-c", joined)
        cmd = exec.CommandContext(execCtx, h.Shell, shellArgs...)
    } else {
        tokens := sanitizeTokens(expandTokens(repl, h.Command))
        if len(tokens) == 0 {
            logger.Warn("no tokens after expansion; skipping")
            return nil
        }
        cmd = exec.CommandContext(execCtx, tokens[0], tokens[1:]...)
    }

    cmd.Env = env
    if h.WorkDir != "" {
        cmd.Dir = filepath.Clean(repl.ReplaceAll(h.WorkDir, ""))
    }

    var stdout, stderr bytes.Buffer
    cmd.Stdout = &stdout
    cmd.Stderr = &stderr

    // Execute
    if err := cmd.Start(); err != nil {
        logger.Error("failed to start command",
            zap.Error(err),
            zap.String("event", e.Name()),
            zap.String("cmd", strings.Join(cmd.Args, " ")),
        )
        if h.AbortOnError {
            return caddy.ErrEventAborted
        }
        return nil
    }

    done := make(chan error, 1)
    go func() { done <- cmd.Wait() }()

    var runErr error
    select {
    case <-execCtx.Done():
        // Context deadline or cancellation
        if cmd.Process != nil {
            _ = cmd.Process.Kill()
        }
        runErr = execCtx.Err()
    case err := <-done:
        runErr = err
    }

    // Log outputs
    outStr := strings.TrimSpace(stdout.String())
    errStr := strings.TrimSpace(stderr.String())
    if outStr != "" {
        logger.Debug("exec stdout", zap.String("event", e.Name()), zap.String("stdout", trunc(outStr)))
    }
    if errStr != "" {
        logger.Debug("exec stderr", zap.String("event", e.Name()), zap.String("stderr", trunc(errStr)))
    }

    if runErr != nil {
        // If exit error, include code
        code := exitCode(runErr)
        // Distinguish timeout from other failures for clearer diagnostics
        level := logger.Error
        if errors.Is(runErr, context.DeadlineExceeded) {
            level = logger.Error
        }
        level("exec failed",
            zap.Error(runErr),
            zap.String("event", e.Name()),
            zap.Int("exit_code", code),
            zap.String("cmd", strings.Join(cmd.Args, " ")),
        )
        if h.AbortOnError {
            return caddy.ErrEventAborted
        }
        return nil
    }

    logger.Info("exec succeeded", zap.String("event", e.Name()), zap.String("cmd", strings.Join(cmd.Args, " ")))
    return nil
}

// UnmarshalCaddyfile implements caddyfile.Unmarshaler.
func (h *ExecHandler) UnmarshalCaddyfile(d *caddyfile.Dispenser) error {
    // Inline args: exec <cmd> [args...]
    if args := d.RemainingArgs(); len(args) > 0 {
        // Some Caddy versions may include the handler token as first arg; strip if so
        if len(args) > 0 && strings.EqualFold(args[0], "exec") {
            args = args[1:]
        }
        h.Command = append([]string{}, args...)
    }
    for d.NextBlock(0) {
        switch d.Val() {
        case "command":
            h.Command = h.Command[:0]
            for d.NextArg() {
                h.Command = append(h.Command, d.Val())
            }
            if len(h.Command) == 0 {
                return d.ArgErr()
            }
        case "shell":
            if !d.NextArg() {
                return d.ArgErr()
            }
            h.Shell = d.Val()
        case "shell_args":
            // shell_args <arg1> <arg2> ...
            h.ShellArgs = h.ShellArgs[:0]
            for d.NextArg() {
                h.ShellArgs = append(h.ShellArgs, d.Val())
            }
        case "timeout":
            if !d.NextArg() {
                return d.ArgErr()
            }
            durStr := d.Val()
            td, err := time.ParseDuration(durStr)
            if err != nil {
                return d.Errf("invalid duration: %s", durStr)
            }
            h.Timeout = caddy.Duration(td)
        case "work_dir":
            if !d.NextArg() {
                return d.ArgErr()
            }
            h.WorkDir = d.Val()
        case "env":
            // env KEY value
            for d.NextArg() {
                key := d.Val()
                if !d.NextArg() {
                    return d.ArgErr()
                }
                val := d.Val()
                if h.Env == nil {
                    h.Env = make(map[string]string)
                }
                h.Env[key] = val
            }
        case "abort_on_error":
            if !d.NextArg() {
                return d.ArgErr()
            }
            switch strings.ToLower(d.Val()) {
            case "true", "on", "1":
                h.AbortOnError = true
            case "false", "off", "0":
                h.AbortOnError = false
            default:
                return d.Errf("invalid boolean: %s", d.Val())
            }
        default:
            return d.Errf("unrecognized subdirective: %s", d.Val())
        }
    }
    return nil
}

// Helper: expand tokens with replacer.
func expandTokens(repl *caddy.Replacer, tokens []string) []string {
    if len(tokens) == 0 {
        return nil
    }
    out := make([]string, len(tokens))
    for i, t := range tokens {
        out[i] = repl.ReplaceAll(t, "")
    }
    return out
}

// sanitizeTokens removes a leading "exec" token that may appear when using
// the Caddyfile shorthand: on <event> exec <cmd> [args...]
func sanitizeTokens(tokens []string) []string {
    if len(tokens) > 0 && strings.EqualFold(tokens[0], "exec") {
        return tokens[1:]
    }
    return tokens
}

// Helper: extract exit code if possible.
func exitCode(err error) int {
    var ee *exec.ExitError
    if errors.As(err, &ee) {
        if ws, ok := ee.Sys().(interface{ ExitStatus() int }); ok {
            return ws.ExitStatus()
        }
    }
    return -1
}

// Simple wrappers to avoid importing zap explicitly in every spot.
func trunc(s string) string {
    const max = 4096
    if len(s) > max {
        return s[:max] + "..."
    }
    return s
}

// isValidEnvKey validates POSIX-like environment variable names: [A-Za-z_][A-Za-z0-9_]*
func isValidEnvKey(key string) bool {
    if key == "" {
        return false
    }
    for i, r := range key {
        if i == 0 {
            if !(r == '_' || (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z')) {
                return false
            }
            continue
        }
        if !(r == '_' || (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')) {
            return false
        }
    }
    return true
}

// Interface guards
var _ caddy.Module = (*ExecHandler)(nil)
var _ caddyfile.Unmarshaler = (*ExecHandler)(nil)