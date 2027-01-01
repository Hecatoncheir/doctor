//go:build !linux

package main

import (
	"context"
	"errors"

	"github.com/Hecatoncheir/doctor/internal/app"
)

var noPacnew = errors.New("pacnew доступен на Arch Linux")

func pacnewPlan(*app.App, request) (plan, error)    { return plan{}, noPacnew }
func pacnewHelper(context.Context, []string) error  { return noPacnew }
func pacnewDiff([]string, bool) error               { return noPacnew }
func pacnewMenu(*app.App, request) (request, error) { return request{}, noPacnew }
