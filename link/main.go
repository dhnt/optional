package main

import (
	"github.com/dhnt/optional/internal/toolrun"
	_ "github.com/qiangli/coreutils/cmds/link"
)

func main() {
	toolrun.Main("link")
}
