package main

import (
	"github.com/dhnt/optional/internal/toolrun"
	_ "github.com/qiangli/coreutils/cmds/nproc"
)

func main() {
	toolrun.Main("nproc")
}
