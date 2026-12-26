package main

import (
	"github.com/dhnt/optional/internal/toolrun"
	_ "github.com/qiangli/coreutils/cmds/seq"
)

func main() {
	toolrun.Main("seq")
}
