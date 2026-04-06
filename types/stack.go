package types

// Frame describes a single stack frame.
type Frame struct {
	Function string
	File     string
	Line     int
}

// Stack is a captured call stack.
type Stack []Frame
