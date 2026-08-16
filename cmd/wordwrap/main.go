package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"wordwrap2"
)

func main() {
	width := 80
	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		if args[i] == "-width" && i+1 < len(args) {
			if w, err := strconv.Atoi(args[i+1]); err == nil {
				width = w
			}
			i++
		}
	}
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	var sb strings.Builder
	for sc.Scan() {
		sb.WriteString(sc.Text())
		sb.WriteString("\n")
	}
	for _, line := range wordwrap2.Wrap(sb.String(), width) {
		fmt.Println(line)
	}
}
