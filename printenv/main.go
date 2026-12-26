package main

import (
	"github.com/dhnt/optional/internal/toolrun"
	_ "github.com/qiangli/coreutils/cmds/printenv"
)

func main() {
	toolrun.Main("printenv")
}
