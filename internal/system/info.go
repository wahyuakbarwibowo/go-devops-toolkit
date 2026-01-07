package system

import (
	"fmt"
	"runtime"
)

func SystemInfo() {
	fmt.Println("🖥 OS:", runtime.GOOS)
	fmt.Println("🏗 ARCH:", runtime.GOARCH)
	fmt.Println("⚙ CPU:", runtime.NumCPU())
}
