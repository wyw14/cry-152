package hoist

import (
    "errors"
    "testing"
)

func TestHoistOverloadIdentityReachesEstopPolicy(t *testing.T) {
    err := WrapDeviceError("h1", ErrOverload)
    if !errors.Is(err, ErrOverload) { t.Fatalf("overload identity lost: %v", err) }
}
