package main

import (
	"zbot/backend/internal/config"
	einoengine "zbot/backend/internal/engine/eino"
)

func configureDelegation(engine *einoengine.Adapter, cfg config.DelegationConfig) {
	engine.SetDepthCap(cfg.MaxDepth)
	engine.SetParallelLimit(cfg.MaxParallelChildren)
}
