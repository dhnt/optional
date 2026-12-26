package main

import (
	"github.com/dhnt/optional/internal/toolrun"
	_ "github.com/qiangli/coreutils/cmds/truncate"
)

func main() {
	toolrun.Main("truncate")
}
