// SPDX-License-Identifier: AGPL-3.0-only

//go:build !windows

package main

import "fmt"

func main() {
	fmt.Println("fileinspect is a Windows program. Build it with GOOS=windows.")
}
