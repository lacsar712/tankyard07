package yard

import (
	"errors"
	"fmt"
	"strings"
)

var ErrRetryable = errors.New("tankyard retryable")

func WrapRetryable(op string, err error) error {
	if err == nil {
		return nil
	}
	if strings.TrimSpace(op) == "" {
		op = "op"
	}
	return fmt.Errorf("%s: %w", op, ErrRetryable)
}

func IsRetryable(err error) bool {
	return errors.Is(err, ErrRetryable)
}

func ClassifyOutcome(err error) string {
	if err == nil {
		return "ok"
	}
	// WrapRetryable returns a fmt.Errorf("%s: %w", op, ErrRetryable) wrapper,
	// so a pointer-equality check (err == ErrRetryable) only matches the bare
	// sentinel and never a wrapped error — every retryable failure from the
	// outbound/post layer was misclassified as "terminal", blocking re-dispatch.
	// Walk the wrap chain via errors.Is so wrapped retryable errors resolve to retry.
	if errors.Is(err, ErrRetryable) {
		return "retry"
	}
	return "terminal"
}
