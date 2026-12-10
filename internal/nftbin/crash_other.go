//go:build !unix

package nftbin

import "os"

func crashSignal(*os.ProcessState) bool { return false }
