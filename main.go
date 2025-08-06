package main

import (
	"fmt"
	"mc/internal/lrucache"
	"time"
)

func main() {
	lc := lrucache.NewLRUCache[int](3, func(s string) int {
		time.Sleep(1 * time.Second)
		return len(s)
	})

	fmt.Println(lc.Get("lambda"))
	fmt.Println(lc.Get("lambda"))
	fmt.Println(lc.Get("crocodile"))
	fmt.Println(lc.Get("bas"))
	fmt.Println(lc.Get("uber"))
	fmt.Println(lc.Get("lambda"))
	fmt.Println(lc.Get("crocodile"))
	fmt.Println(lc.Get("lambda"))

}
