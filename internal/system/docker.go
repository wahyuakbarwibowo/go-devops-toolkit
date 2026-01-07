package system

import (
	"fmt"
	"os/exec"
)

func CheckDocker() {
	cmd := exec.Command("docker", "--version")
	output, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Println("❌ Docker not installed")
		return
	}
	fmt.Println("✅ Docker found:", string(output))
}
