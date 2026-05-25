//go:generate mockery --name TxManager --dir=. --output=./department/mocks --outpkg=mocks
package usecase

import (
	"context"

	"gorm.io/gorm"
)

type TxManager interface {
	Do(ctx context.Context, fn func(tx *gorm.DB) error) error
}
