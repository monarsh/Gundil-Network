//go:build !windows

package main

func isWindowsService() bool { return false }

func runService(string, string) {}
