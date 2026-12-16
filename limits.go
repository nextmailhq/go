package nextmail

import (
	"context"

	"nextmail.sh/internal/paths"
)

func (s *LimitsService) Get(ctx context.Context, opts ...RequestOption) (Object, error) {
	o := newCallOptions("limits.get", opts)

	return s.t.object(ctx, o, call{path: paths.Limits})
}
