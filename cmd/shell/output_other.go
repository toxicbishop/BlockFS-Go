//go:build !windows

package main

func setupOutput() (func(), error) { return func() {}, nil }
