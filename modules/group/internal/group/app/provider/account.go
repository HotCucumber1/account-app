package provider

import (
	"context"
	"uuid"
)

type AccountProvider interface {
	AssertExists(ctx context.Context, accountID uuid.UUID) error
}
