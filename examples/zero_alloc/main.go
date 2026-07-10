package main

import (
	"fmt"

	"github.com/oarkflow/wuid"
)

func main() {
	buf := make([]byte, 0, wuid.EncodedLen)
	for i := 0; i < 3; i++ {
		buf = buf[:0]
		buf = wuid.AppendNewText(buf)
		fmt.Println(string(buf))
	}
}
