package main

import (
	"fmt"

	"github.com/agreen254/gator/internal/config"
)

func main() {
	cfg, err := config.Read()
	if err != nil {
		panic(err)
	}
	fmt.Println(cfg)

	cfg.SetUser("aaron")
	cfg, err = config.Read()
	if err != nil {
		panic(err)
	}

	fmt.Println(cfg)
}
