// Package selfhost runs the whole app from one binary: `./lanes up` unpacks
// the embedded frontend, prepares .env and the database on first start, then
// supervises the web server, queue worker, scheduler and Reverb as child
// processes of the same binary.
//
// Laravel Go runs those as separate commands and reads public/ from disk, so
// this is one file and one command, not one process.
package selfhost

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

// Children are the commands `up` runs, in start order.
var Children = []string{"serve", "queue:work", "schedule:work", "reverb:start"}

// Run implements `lanes up [-dir path] [-without name,...]` and returns the
// process exit code.
func Run(public fs.FS, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("up", flag.ContinueOnError)
	flags.SetOutput(stderr)
	dir := flags.String("dir", "", "where the app keeps .env, public/ and storage/ (default: APP_BASE_PATH or the current directory)")
	without := flags.String("without", "", "comma-separated children to skip, such as reverb:start")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	self, err := os.Executable()
	if err != nil {
		fmt.Fprintln(stderr, "up:", err)
		return 1
	}
	base := *dir
	if base == "" {
		base = os.Getenv("APP_BASE_PATH")
	}
	if base == "" {
		base, _ = os.Getwd()
	}
	base, _ = filepath.Abs(base)

	log := func(format string, a ...any) { fmt.Fprintf(stdout, "[up] "+format+"\n", a...) }
	if err := Prepare(public, base, log); err != nil {
		fmt.Fprintln(stderr, "up:", err)
		return 1
	}
	if err := firstRun(self, base, log); err != nil {
		fmt.Fprintln(stderr, "up:", err)
		return 1
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	skip := map[string]bool{}
	for name := range strings.SplitSeq(*without, ",") {
		skip[strings.TrimSpace(name)] = true
	}
	var wg sync.WaitGroup
	var mu sync.Mutex // serialises output lines from all children
	for _, name := range Children {
		if skip[name] {
			continue
		}
		wg.Go(func() { supervise(ctx, self, base, name, stdout, &mu) })
	}
	log("running %s (Ctrl+C stops everything)", strings.Join(running(skip), ", "))
	<-ctx.Done()
	log("stopping…")
	wg.Wait()
	log("stopped")

	return 0
}

func running(skip map[string]bool) []string {
	var out []string
	for _, c := range Children {
		if !skip[c] {
			out = append(out, c)
		}
	}

	return out
}

// Prepare makes base runnable: it unpacks the embedded public/ files when the
// binary carries a newer build, and creates the storage directories. A source
// checkout (one with a go.mod) is left alone; there `npm run build` owns
// public/.
func Prepare(public fs.FS, base string, log func(string, ...any)) error {
	for _, d := range []string{"storage/app/private", "storage/app/public", "storage/framework/sessions", "storage/logs"} {
		if err := os.MkdirAll(filepath.Join(base, d), 0o755); err != nil {
			return err
		}
	}
	if _, err := os.Stat(filepath.Join(base, "go.mod")); err == nil {
		return nil
	}
	manifest, err := fs.ReadFile(public, "build/manifest.json")
	if err != nil {
		manifest, err = fs.ReadFile(public, "build/.vite/manifest.json")
	}
	if err != nil {
		return errors.New("this binary was built without frontend assets: run `npm run build` before `go build`")
	}
	sum := sha256.Sum256(manifest)
	stamp := hex.EncodeToString(sum[:])
	marker := filepath.Join(base, "public", "build", ".stamp")
	if current, err := os.ReadFile(marker); err == nil && string(current) == stamp {
		return nil
	}
	log("unpacking frontend assets into %s", filepath.Join(base, "public"))
	_ = os.RemoveAll(filepath.Join(base, "public", "build"))

	err = fs.WalkDir(public, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		dst := filepath.Join(base, "public", filepath.FromSlash(path))
		if d.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		b, err := fs.ReadFile(public, path)
		if err != nil {
			return err
		}
		return os.WriteFile(dst, b, 0o644)
	})
	if err != nil {
		return err
	}

	return os.WriteFile(marker, []byte(stamp), 0o644)
}

// firstRun writes .env with fresh secrets when there is none, then runs the
// migrations.
func firstRun(self, base string, log func(string, ...any)) error {
	env := filepath.Join(base, ".env")
	if _, err := os.Stat(env); errors.Is(err, os.ErrNotExist) {
		log("writing %s with new secrets", env)
		if err := os.WriteFile(env, []byte(defaultEnv()), 0o600); err != nil {
			return err
		}
		if err := command(self, base, "key:generate", "--force").Run(); err != nil {
			return fmt.Errorf("key:generate: %w", err)
		}
	}
	log("running migrations")
	cmd := command(self, base, "migrate", "--force")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr

	return cmd.Run()
}

func defaultEnv() string {
	return strings.Join([]string{
		"APP_NAME=Lanes",
		"APP_ENV=production",
		"APP_DEBUG=false",
		"APP_KEY=",
		"APP_URL=http://localhost:8000",
		"",
		// WAL + synchronous=NORMAL: commits don't wait for a disk flush
		// (7-8x the write throughput in bench/). An app crash loses nothing;
		// a power cut may lose the last commits, never corrupts the file.
		"DATABASE_URL=sqlite:storage/database.sqlite?_pragma=synchronous(normal)",
		"SESSION_DRIVER=database",
		"CACHE_STORE=database",
		"QUEUE_CONNECTION=database",
		"",
		"BROADCAST_CONNECTION=reverb",
		"REVERB_APP_ID=board",
		"REVERB_APP_KEY=" + randomHex(16),
		"REVERB_APP_SECRET=" + randomHex(32),
		"REVERB_HOST=localhost",
		"REVERB_PORT=8080",
		"REVERB_SCHEME=http",
		"",
		"MAIL_MAILER=log",
		"",
	}, "\n")
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)

	return hex.EncodeToString(b)
}

func command(self, base string, args ...string) *exec.Cmd {
	cmd := exec.Command(self, args...)
	cmd.Dir = base
	cmd.Env = append(os.Environ(), "APP_BASE_PATH="+base)

	return cmd
}

// supervise runs one child until ctx ends, restarting it with backoff when it
// exits on its own. On shutdown the child gets SIGTERM and up to 25s (the
// framework drains for 20s by default) before it is killed.
func supervise(ctx context.Context, self, base, name string, out io.Writer, mu *sync.Mutex) {
	lines := &prefixWriter{w: out, prefix: "[" + name + "] ", mu: mu}
	backoff := time.Second
	for ctx.Err() == nil {
		cmd := exec.CommandContext(ctx, self, name)
		cmd.Dir = base
		cmd.Env = append(os.Environ(), "APP_BASE_PATH="+base)
		cmd.Stdout, cmd.Stderr = lines, lines
		cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
		cmd.WaitDelay = 25 * time.Second
		started := time.Now()
		err := cmd.Run()
		if ctx.Err() != nil {
			return
		}
		if time.Since(started) > time.Minute {
			backoff = time.Second
		}
		fmt.Fprintf(lines, "exited (%v); restarting in %s\n", err, backoff)
		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
		}
		backoff = min(backoff*2, 30*time.Second)
	}
}

// prefixWriter tags each line of a child's output with its name.
type prefixWriter struct {
	w      io.Writer
	prefix string
	mu     *sync.Mutex
	buf    []byte
}

func (p *prefixWriter) Write(b []byte) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.buf = append(p.buf, b...)
	for {
		i := strings.IndexByte(string(p.buf), '\n')
		if i < 0 {
			break
		}
		if _, err := fmt.Fprintf(p.w, "%s%s\n", p.prefix, p.buf[:i]); err != nil {
			return 0, err
		}
		p.buf = p.buf[i+1:]
	}

	return len(b), nil
}
