package main

import (
	"github.com/dhnt/optional/internal/toolrun"
	_ "github.com/qiangli/coreutils/cmds/ptx"
)

func main() {
	toolrun.Main("ptx")
}
