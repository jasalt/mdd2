package main

import (
	"os"

	_ "github.com/glojurelang/glojure/pkg/glj"
	"github.com/glojurelang/glojure/pkg/gljmain"
	_ "github.com/glojurelang/glojure/pkg/gljmain/interactive"
	_ "mdd2-platform-comparison-glj/interopd2"
)

func main() {
	gljmain.Main(os.Args[1:])
}
