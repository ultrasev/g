// Package obfuscate provides g's reversible string encoding (the `-encode`
// command). It applies the gofast cipher — obfuscation, not encryption.
package obfuscate

import (
	gio "gitlab.com/slippery/gofast/io"
)

func Encode(s string) string {
	return gio.Encrypt(s)
}
