package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/ronli-io/memosatchel/internal/app"
	"github.com/ronli-io/memosatchel/internal/history"
	"github.com/ronli-io/memosatchel/internal/ledger"
	"github.com/ronli-io/memosatchel/internal/mcp"
	"github.com/ronli-io/memosatchel/internal/measure"
	"github.com/ronli-io/memosatchel/internal/owner"
)

func main() {
	if run(context.Background(), os.Args[1:]) != nil {
		fmt.Fprintln(os.Stderr, "MemoSatchel unavailable. Check command, permissions and lock state.")
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) > 0 && (args[0] == "device-stdio" || args[0] == "device-pair" || args[0] == "device-client") {
		return deviceCommand(ctx, args)
	}
	if len(args) >= 1 && (args[0] == "restore" || args[0] == "import") {
		if args[len(args)-1] != "--accept-history" {
			fmt.Fprintln(os.Stderr, "Backups may restore deleted material. Re-review before sharing. Append --accept-history to proceed.")
			return fmt.Errorf("missing acknowledgement")
		}
		dir, e := filepath.Abs(args[1])
		if e != nil {
			return e
		}
		if args[0] == "restore" && len(args) == 5 {
			return owner.Recover(dir, args[2], args[3])
		}
		if args[0] == "import" && len(args) == 4 {
			return owner.ImportPlaintext(dir, args[2])
		}
		return fmt.Errorf("usage")
	}
	if len(args) == 2 {
		dir, e := filepath.Abs(args[1])
		if e != nil {
			return e
		}
		switch args[0] {
		case "rehearse":
			return ledger.Rehearse(dir)
		case "verify":
			return ledger.Verify(dir)
		case "init":
			return owner.Init(dir)
		case "owner":
			return owner.Serve(dir)
		}
	}
	if len(args) == 3 && args[0] == "stdio" {
		b, r, w, e := app.Connect(ctx, args[1], args[2])
		if e != nil {
			return e
		}
		return mcp.Run(ctx, b, r, w)
	}
	if len(args) == 1 {
		switch args[0] {
		case "history":
			return history.Generate(os.Stdout, time.Now())
		case "bench":
			exe, e := os.Executable()
			if e != nil {
				return e
			}
			return measure.Run(ctx, exe, os.Stdout)
		}
	}
	return fmt.Errorf("usage")
}
