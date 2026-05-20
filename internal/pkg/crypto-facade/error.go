package crypto_facade

import (
	"fmt"
)

var (
	ErrChainClientNotFoundByChainName = func(chain string) error {
		return fmt.Errorf("chain client not found by chain name = %q", chain)
	}
)
