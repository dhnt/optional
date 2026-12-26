package main

import (
	"github.com/dhnt/optional/internal/toolrun"
	_ "github.com/qiangli/yoke/cmds/atq"
)

func main() {
	toolrun.Main("atq")
}
