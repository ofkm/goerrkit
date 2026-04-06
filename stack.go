package goerrkit

import "runtime"

// Frame describes a single stack frame.
type Frame struct {
	Function string
	File     string
	Line     int
}

// Stack is a captured call stack.
type Stack []Frame

func captureStack(skip int) Stack {
	pcs := make([]uintptr, 32)
	n := runtime.Callers(skip, pcs)
	if n == 0 {
		return nil
	}

	frames := runtime.CallersFrames(pcs[:n])
	stack := make(Stack, 0, n)
	for {
		frame, more := frames.Next()
		stack = append(stack, Frame{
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

func cloneStack(stack Stack) Stack {
	if len(stack) == 0 {
		return nil
	}

	cloned := make(Stack, len(stack))
	copy(cloned, stack)
	return cloned
}
