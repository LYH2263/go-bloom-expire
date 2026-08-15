
package cbloom

import "testing"

func TestDelete(t *testing.T) {
	f := New(1024)
	f.Put("only")
	f.Delete("only")
	if f.Contains("only") {
		t.Fatal("should be gone")
	}
}
