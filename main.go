package main

import (
	"fmt"

	gosayhello "github.com/AlyDap/go-say-hello/v2"
)

func main() {
	fmt.Println(gosayhello.SayHello("Ali"))

	// pakai go mod init "link github nama_module" di say & app
	// pakai git tag v1.0.0 dan git push v1.0.0 idi say
	// pakai go mod init & go get "link github nama_module" di app
}
