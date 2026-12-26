package main

import (
	"github.com/dhnt/optional/internal/toolrun"
	_ "github.com/qiangli/coreutils/cmds/tac"
)

func main() {
	toolrun.Main("tac")
}
