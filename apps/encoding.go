package apps

import (
	"gitlab.com/slippery/gofast/io"
)

func EncodeString(s string) string {
	return io.Encrypt(s)
}

