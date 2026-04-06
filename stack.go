package goerrkit

import (
	"runtime"

	"github.com/ofkm/goerrkit/types"
)

func captureStack(skip int) types.Stack {
	pcs := make([]uintptr, 32)
	n := runtime.Callers(skip, pcs)
	if n == 0 {
		return nil
	}

	frames := runtime.CallersFrames(pcs[:n])
	stack := make(types.Stack, 0, n)
	for {
		frame, more := frames.Next()
		stack = append(stack, types.Frame{
			Function: frame.Function,
			File:     frame.File,
			Line:     frame.Line,
		})
		if !more {
			break
		}
	}

	return stack
}

func cloneStack(stack types.Stack) types.Stack {
	if len(stack) == 0 {
		return nil
	}

	cloned := make(types.Stack, len(stack))
	copy(cloned, stack)
	return cloned
}
