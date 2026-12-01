package plan

import (
	"fmt"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

func invalidf(format string, args ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{netengine.ErrInvalidState}, args...)...)
}

func unsupportedf(format string, args ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{netengine.ErrUnsupported}, args...)...)
}
