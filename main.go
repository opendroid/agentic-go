package main

import (
	"github.com/opendroid/agentic-go/gensers"
	"github.com/opendroid/agentic-go/logger"
	"go.uber.org/fx"
)

func main() {
	fx.New(
		logger.Module,
		gensers.Module,
	).Run()
}
