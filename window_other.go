//go:build !windows

package main

func openNative(url string) bool { return false }
