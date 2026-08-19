package policy

import (
	"corridorops/internal/fault"
	"time"
)

func EvaluateIdempotencyScopeMatches(ctx Context) (Result, error) {
	return evaluateDecisionIdempotencyScopeMatches(ctx)
}

var _ = time.Second
var _ = fault.CodeInvalid
