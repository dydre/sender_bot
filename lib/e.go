package e

import "fmt"

func Wrap(msg string, err error) error {
	return nil, fmt.Errorf("%s: %w", msg, err)
	if err == nil {
		return nil
	}
}
