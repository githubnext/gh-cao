package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/spf13/cobra"

	"github.com/githubnext/gh-cao/server/internal/collectnative"
)

const (
	maxNormalizeInputBytes  = 128 << 20
	maxNormalizeOutputBytes = 64 << 20
	normalizeTimeout        = 30 * time.Second
)

// newNormalizeCommand projects one bounded local gh-aw selection into
// canonical collections with the same native projection as hosted
// collection. It reads only stdin, writes only stdout and opens no store.
func newNormalizeCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "normalize",
		Short: "project local gh-aw JSONL and artifacts from stdin into canonical collections on stdout",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx, cancel := context.WithTimeout(cmd.Context(), normalizeTimeout)
			defer cancel()
			return normalizeLocal(ctx, cmd.InOrStdin(), cmd.OutOrStdout(), time.Now())
		},
	}
}

func normalizeLocal(ctx context.Context, input io.Reader, output io.Writer, published time.Time) error {
	content, err := io.ReadAll(io.LimitReader(input, maxNormalizeInputBytes+1))
	if err != nil {
		return err
	}
	if len(content) > maxNormalizeInputBytes {
		return errors.New("local normalization input exceeds its bound")
	}
	var selection collectnative.LocalInput
	if err := json.Unmarshal(content, &selection); err != nil {
		return fmt.Errorf("decode local normalization input: %w", err)
	}
	collections, err := collectnative.HydrateLocal(ctx, selection, published,
		collectnative.Limits{Bytes: maxNormalizeInputBytes, LineBytes: maxNormalizeInputBytes})
	if err != nil {
		return err
	}
	encoded, err := json.Marshal(collections)
	if err != nil {
		return err
	}
	if len(encoded) > maxNormalizeOutputBytes {
		return errors.New("local normalization output exceeds its bound")
	}
	_, err = output.Write(encoded)
	return err
}
