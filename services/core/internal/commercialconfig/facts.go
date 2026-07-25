package commercialconfig

import (
	"errors"

	"github.com/zapna/core/internal/catalog"
	"github.com/zapna/core/internal/tenantscope"
)

type Paise = catalog.Paise

type Facts struct {
	Scope                              tenantscope.Scope
	Version                            int64
	MinimumOrderSubtotalPaise          Paise
	DeliveryFeePaise                   Paise
	FreeDeliverySubtotalThresholdPaise Paise
}

var (
	ErrInvalidScope                 = errors.New("commercial configuration scope is invalid")
	ErrInvalidVersion               = errors.New("commercial configuration version is invalid")
	ErrInvalidMinimumOrderSubtotal  = errors.New("commercial configuration minimum is invalid")
	ErrInvalidDeliveryFee           = errors.New("commercial configuration delivery fee is invalid")
	ErrInvalidFreeDeliveryThreshold = errors.New("commercial configuration free-delivery threshold is invalid")
)

func (facts Facts) Validate() error {
	switch {
	case !facts.Scope.CanonicalUUIDs():
		return ErrInvalidScope
	case facts.Version <= 0:
		return ErrInvalidVersion
	case facts.MinimumOrderSubtotalPaise <= 0:
		return ErrInvalidMinimumOrderSubtotal
	case facts.DeliveryFeePaise < 0:
		return ErrInvalidDeliveryFee
	case facts.FreeDeliverySubtotalThresholdPaise < facts.MinimumOrderSubtotalPaise:
		return ErrInvalidFreeDeliveryThreshold
	default:
		return nil
	}
}
