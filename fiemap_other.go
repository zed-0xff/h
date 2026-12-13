//go:build !windows && !linux

package main

// buildSparseMapFiemap is the FIEMAP-based sparse map fallback; only
// Linux has it (see fiemap_linux.go).
func buildSparseMapFiemap() bool { return false }
