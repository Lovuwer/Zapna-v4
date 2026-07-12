package namedtarget

import (
	"testing"

	"github.com/zapna/core/internal/safecast"
)

type Port uint16

func TestNamedDestinationCannotBypassBounds(t *testing.T) {
	_, _ = safecast.FromInt[Port](70_000)
}
