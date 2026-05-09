package main

import (
	_ "github.com/nornia/go-admin-starter/server/internal/logic"

	"github.com/gogf/gf/v2/os/gctx"
	"github.com/nornia/go-admin-starter/server/internal/cmd"
)

func main() {
	cmd.Main.Run(gctx.New())
}
