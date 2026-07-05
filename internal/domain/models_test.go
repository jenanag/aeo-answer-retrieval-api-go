package domain

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestErrorHelpers(t *testing.T) {
	t.Parallel()

	debug := &DebugInfo{ProviderRawResponse: "raw", ProviderRequestPayload: "payload", DurationMS: 12}
	err := NewProviderDebugError(CodeProviderUnavailable, "failed", errors.New("boom"), debug)
	if got := ProviderRawResponse(err); got != "raw" {
		t.Fatalf("ProviderRawResponse = %q", got)
	}
	info := ProviderDebugInfo(err)
	if info == nil || info.ProviderRequestPayload != "payload" || info.DurationMS != 12 {
		t.Fatalf("ProviderDebugInfo = %+v", info)
	}
	if got := ErrorCode(context.DeadlineExceeded); got != CodeProviderTimeout {
		t.Fatalf("ErrorCode(deadline) = %q", got)
	}
	if got := HTTPStatusForCode(CodeInvalidProvider); got != 400 {
		t.Fatalf("HTTPStatusForCode invalid provider = %d", got)
	}
	if got := HTTPStatusForCode(CodeProviderTimeout); got != 504 {
		t.Fatalf("HTTPStatusForCode timeout = %d", got)
	}
	if got := HTTPStatusForCode("other"); got != 500 {
		t.Fatalf("HTTPStatusForCode other = %d", got)
	}
}

func TestAppErrorMethods(t *testing.T) {
	t.Parallel()

	base := errors.New("base")
	err := NewError(CodeInternalError, "internal", base)
	if !strings.Contains(err.Error(), CodeInternalError) || !strings.Contains(err.Error(), "base") {
		t.Fatalf("Error() = %q", err.Error())
	}
	if !errors.Is(err.Unwrap(), base) {
		t.Fatalf("Unwrap() = %v, want base", err.Unwrap())
	}
	withoutCause := NewError(CodeValidationError, "validation failed", nil)
	if !strings.Contains(withoutCause.Error(), CodeValidationError) {
		t.Fatalf("Error() = %q", withoutCause.Error())
	}
	var nilErr *AppError
	if nilErr.Error() != "" {
		t.Fatalf("nil Error() = %q", nilErr.Error())
	}
}
