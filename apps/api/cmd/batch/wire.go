//go:build wireinject

package main

import (
	"github.com/google/wire"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/app"
)

func initializeApp(cfg app.Config) (*app.App, error) {
	wire.Build(app.Set)
	return nil, nil
}
