package vxcfixture

import (
	"fmt"
	"io"
)

func report() {
	fmt.Fprintf(io.Discard, "%s", "unused")
}
