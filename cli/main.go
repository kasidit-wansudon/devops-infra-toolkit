package main

import "github.com/kasidit-wansudon/devops-infra-toolkit/cli/cmd"

// version is set when a release is built:
// go build -ldflags "-X main.version=v1.0.0"
var version = "dev"

func main() {
	cmd.Execute(version)
}
