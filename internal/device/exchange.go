package device

import (
	"context"
	"encoding/json"
	"log/slog"
	"os/exec"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ronli-io/memosatchel/internal/domain"
)

type Request struct {
	Host, User, Key, Hosts  string
	Action, Text, ID, Nonce string
	Rev                     int
}

type Result struct {
	Items     []domain.Item
	Truncated bool
}

type caller interface {
	CallTool(context.Context, *sdk.CallToolParams) (*sdk.CallToolResult, error)
}

func (r Request) params() (*sdk.CallToolParams, error) {
	switch r.Action {
	case "search":
		query := domain.Recall{Query: r.Text}
		return &sdk.CallToolParams{Name: "memory_recall", Arguments: query}, query.Validate()
	case "submit":
		proposal := domain.Proposal{Text: r.Text, Kind: "fact", IdempotencyKey: r.Nonce, TargetID: r.ID, ExpectedRevision: r.Rev}
		return &sdk.CallToolParams{Name: "memory_propose", Arguments: proposal}, proposal.Validate()
	}
	return nil, domain.ErrInvalid
}

// One explicit action opens one authenticated session. Never cache a response,
// retry a write or fall back to a different transport on failure.
func Run(ctx context.Context, r Request) (Result, error) {
	args, err := arguments(r.Host, r.User, r.Key, r.Hosts)
	if err != nil {
		return Result{}, err
	}
	if _, err = r.params(); err != nil {
		return Result{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/usr/bin/ssh", args...)
	cmd.Env = []string{"PATH=/usr/bin:/bin", "LC_ALL=C"}
	client := sdk.NewClient(&sdk.Implementation{Name: "MemoSatchel", Version: "0.1.0"}, &sdk.ClientOptions{Logger: slog.New(slog.DiscardHandler)})
	session, err := client.Connect(ctx, &sdk.CommandTransport{Command: cmd}, nil)
	if err != nil {
		return Result{}, domain.ErrUnavailable
	}
	defer session.Close()
	return Exchange(ctx, session, r)
}

// Exchange applies the desktop contract to one authenticated SDK session.
func Exchange(ctx context.Context, c caller, r Request) (Result, error) {
	params, err := r.params()
	if err != nil {
		return Result{}, err
	}
	out, err := c.CallTool(ctx, params)
	if err != nil || out == nil || out.IsError {
		return Result{}, domain.ErrUnavailable
	}
	data, err := json.Marshal(out.StructuredContent)
	if err != nil || len(data) > 3*1024 {
		return Result{}, domain.ErrUnavailable
	}
	if r.Action == "submit" {
		var receipt domain.Receipt
		if json.Unmarshal(data, &receipt) != nil || receipt.Status != "pending" || receipt.ProposalID == "" {
			return Result{}, domain.ErrUnavailable
		}
		return Result{}, nil
	}
	var page domain.Result
	if json.Unmarshal(data, &page) != nil || page.Items == nil || len(page.Items) > 5 {
		return Result{}, domain.ErrUnavailable
	}
	for _, item := range page.Items {
		if item.Revision < 1 || item.ID == "" || item.Text == "" {
			return Result{}, domain.ErrUnavailable
		}
	}
	return Result{Items: page.Items, Truncated: page.Truncated}, nil
}
