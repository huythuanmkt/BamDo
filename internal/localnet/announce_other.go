//go:build !windows

package localnet

import "context"

func Announce(_ Candidate, _ string, _ uint16, _ func(error)) (context.CancelFunc, error) {
	return func() {}, nil
}
