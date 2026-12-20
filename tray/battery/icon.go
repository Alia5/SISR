//go:build !windows

package battery

import "errors"

func Icon(Level) ([]byte, error) {
	return nil, errors.ErrUnsupported
}
