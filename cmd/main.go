package main

import (
	"fmt"
	"os"

	"infra-helper/internal/system"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: infra-helper [check-docker|check-k8s|sys-info]")
		return
	}

	switch os.Args[1] {
	case "check-docker":
		system.CheckDocker()
	case "check-k8s":
		system.CheckKubernetes()
	case "sys-info":
		system.SystemInfo()
	default:
		fmt.Println("Unknown command")
	}
}
