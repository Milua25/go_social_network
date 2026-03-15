package main

import (
	"fmt"
	"os/exec"
	"strings"
)

func main() {
	cmd := exec.Command("ls", "-l")
	output, err := cmd.Output()
	if err != nil {
		panic(err)
	}
	fmt.Println(string(output))

	cmd = exec.Command("pwd")
	output, err = cmd.Output()
	if err != nil {
		panic(err)
	}
	fmt.Println(string(output))

	// set input for the command
	cmd = exec.Command("grep", "hello")
	cmd.Stdin = strings.NewReader("hello\nworld\nhello\n")
	output, err = cmd.Output()
	if err != nil {
		panic(err)
	}
	fmt.Println(string(output))
}
