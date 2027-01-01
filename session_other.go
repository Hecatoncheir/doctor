//go:build !linux

package main

import "context"

func restoreMCPSession(context.Context) {}
