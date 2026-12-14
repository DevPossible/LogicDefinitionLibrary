//go:build unix

package cli

import "os"

func enableImportDisplay(*os.File) (func(), error) { return func() {}, nil }
