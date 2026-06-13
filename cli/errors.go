package cli

import (
	"errors"

	"github.com/tamnd/figshare-cli/figshare"
)

func isNotFound(err error) bool {
	return errors.Is(err, figshare.ErrNotFound)
}
