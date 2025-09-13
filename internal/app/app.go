package app

import (
	"api-api3-single/internal/delivery"
	"fmt"
	"log"
	"net/http"
	_ "net/http/pprof"
	"os"
)

func Run() {
	go func() {
		log.Println(http.ListenAndServe("localhost:6060", nil))
	}()

	c, err := InitContainer()
	if err != nil {
		fmt.Println("init container err:", err)
		os.Exit(1)
	}

	err = c.Invoke(func(router *delivery.Router) error {
		return router.Start()
	})
	if err != nil {
		fmt.Println("Router start err:", err)
		os.Exit(1)
		return
	}
}
