package system

import (
	"fmt"
	"os/exec"
)

func CheckKubernetes() {
	cmd := exec.Command("kubectl", "version", "--client")
	output, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Println("❌ kubectl not installed")
		return
	}
	fmt.Println("✅ kubectl found:", string(output))
}
