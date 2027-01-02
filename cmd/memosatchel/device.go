package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/ronli-io/memosatchel/internal/app"
	"github.com/ronli-io/memosatchel/internal/device"
	"github.com/ronli-io/memosatchel/internal/domain"
	"github.com/ronli-io/memosatchel/internal/mcp"
)

func deviceCommand(ctx context.Context, args []string) error {
	switch {
	case len(args) == 5 && args[0] == "device-client":
		data, err := device.Client(args[1], args[2], args[3], args[4])
		if err != nil {
			return err
		}
		_, err = fmt.Println(string(data))
		return err
	case len(args) == 4 && args[0] == "device-pair":
		if !strings.HasSuffix(args[3], ".pub") {
			return domain.ErrInvalid
		}
		f, err := os.Open(args[3])
		if err != nil {
			return err
		}
		defer f.Close()
		key, err := io.ReadAll(io.LimitReader(f, 4098))
		if err != nil {
			return err
		}
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		pin, err := app.DevicePin(ctx, args[1], args[2])
		if err != nil {
			return err
		}
		line, err := device.Pair(exe, args[1], args[2], pin, string(key))
		if err != nil {
			return err
		}
		_, err = fmt.Println(line)
		return err
	case len(args) == 4 && args[0] == "device-stdio":
		// The account's restricted key selects the connection. Never interpret
		// client input as a command, scope, credential, directory or identity.
		if os.Getenv("SSH_ORIGINAL_COMMAND") != "memosatchel-v1" || os.Getenv("SSH_TTY") != "" {
			return domain.ErrDenied
		}
		b, read, write, err := app.ConnectDevice(ctx, args[1], args[2], args[3])
		if err != nil {
			return err
		}
		return mcp.Run(ctx, b, read, write)
	}
	return domain.ErrInvalid
}
