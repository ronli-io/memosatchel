package measure

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"runtime"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ronli-io/memosatchel/internal/app"
)

// Run benchmarks fresh local fixtures. Only aggregate measurements leave the run.
func Run(ctx context.Context, executable string, out io.Writer) error {
	w := bufio.NewWriter(out)
	fmt.Fprintf(w, "seed=%d os=%s arch=%s cpus=%d go=%s\n", seed, runtime.GOOS, runtime.GOARCH, runtime.NumCPU(), runtime.Version())
	for _, workers := range []int{1, 8} {
		err := trial(ctx, executable, w, workers)
		if flush := w.Flush(); flush != nil || err != nil {
			return errors.Join(err, flush)
		}
	}
	return nil
}

func trial(ctx context.Context, executable string, out io.Writer, workers int) (err error) {
	dir, err := os.MkdirTemp("/tmp", "ms-bench-")
	if err != nil {
		return errors.New("cannot create temporary fixture directory")
	}
	defer func() {
		if os.RemoveAll(dir) != nil {
			err = errors.Join(err, errors.New("benchmark fixture cleanup failed"))
		}
	}()
	start := time.Now()
	stop, err := app.StartFixture(dir)
	if err != nil {
		return errors.New("cannot start encrypted fixture")
	}
	defer stop()
	fmt.Fprintf(out, "concurrency=%d setup=%s\n", workers, time.Since(start))

	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	var clients []*mcp.ClientSession
	for _, id := range []string{"A", "B", "C", "D", "E"} {
		client := mcp.NewClient(&mcp.Implementation{Name: "memosatchel-benchmark", Version: "0.1.0-dev"}, &mcp.ClientOptions{Logger: slog.New(slog.DiscardHandler)})
		transport := &mcp.CommandTransport{Command: exec.CommandContext(ctx, executable, "stdio", dir, id)}
		start = time.Now()
		session, err := client.Connect(ctx, transport, nil)
		if err != nil {
			return fmt.Errorf("stdio startup failed for %s", id)
		}
		defer session.Close()
		fmt.Fprintf(out, "cold_%s=%s\n", id, time.Since(start))
		clients = append(clients, session)
	}
	failures := batch(ctx, out, clients, workers, "warmup", 500)
	failures += batch(ctx, out, clients, workers, "measured", 10000)
	if err := ctx.Err(); err != nil {
		return err
	}
	if failures > 0 {
		return errors.New("benchmark observed failed calls or unexpected results")
	}
	return nil
}
