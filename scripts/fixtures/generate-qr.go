// Run with `go run scripts/fixtures/generate-qr.go` from the repository root.
// The address is reserved documentation space, never a real device or credential.
package main

import "github.com/skip2/go-qrcode"

func main() {
	if err := qrcode.WriteFile("http://192.0.2.1:4545/remote", qrcode.Medium, 256, "scripts/fixtures/pair-qr.png"); err != nil {
		panic(err)
	}
}
