package main

import (
	"github.com/dhnt/optional/internal/toolrun"
	_ "github.com/qiangli/yoke/cmds/jq"
)

func main() {
	toolrun.Main("jq")
}
