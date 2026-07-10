package main

import (
	"fmt"
	"sync"

	"github.com/oarkflow/wuid"
)

func main() {
	gen, err := wuid.NewShardedGenerator(0)
	if err != nil {
		panic(err)
	}

	var wg sync.WaitGroup
	ids := make(chan wuid.ID, 1000)
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(shard uint64) {
			defer wg.Done()
			for i := 0; i < 125; i++ {
				id, err := gen.NewFromShard(shard)
				if err != nil {
					panic(err)
				}
				ids <- id
			}
		}(uint64(g))
	}
	wg.Wait()
	close(ids)
	fmt.Println("generated", len(ids), "ids")
}
