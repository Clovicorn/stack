## Overview

This project contains the source code for a generic stack implementation in Go. The stack is designed to be type-safe and can hold elements of any type.
Built mainly for personal use.  Feel free to use it if it works for you.

## Usage

You can use this library in your Go applications by importing it. Below is an example of how to use the Stack:

```go
package main

import (
	"fmt"
	"clovicorn/stack"
)

func main() {
	st := stack.NewStack[int]()

	st = st.Push(1)
	st = st.Push(2)
	st = st.Push(3)

	fmt.Println("Top of stack:", st.Peek())

	top := st.Pop()
	fmt.Println("Popped:", top)

	fmt.Println("Is stack empty?", st.IsEmpty())
}
```

## License

See LICSENSE.md

P.S. I was to lazy to write the README.md myself