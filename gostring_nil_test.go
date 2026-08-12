package multierror_test

import (
	"testing"
	"github.com/hashicorp/go-multierror"
)

// TestNilGoString verifies that calling GoString() on a nil *multierror.Error
// does not panic.
func TestNilGoString(t *testing.T) {
	var err *multierror.Error
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("GoString() panicked on nil *Error: %v", r)
		}
	}()
	_ = err.GoString()
}
