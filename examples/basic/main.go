package main

import (
	"fmt"
	"sort"

	"github.com/oarkflow/wuid"
)

func main() {
	id := wuid.New()
	fmt.Println("id:", id.String())
	fmt.Println("uuid:", id.UUIDString())
	fmt.Println("hex:", id.Hex())
	fmt.Println("time:", id.Time().UTC().Format("2006-01-02T15:04:05.000Z"))

	ids := []wuid.ID{wuid.New(), wuid.New(), wuid.New()}
	sort.Slice(ids, func(i, j int) bool { return ids[i].Less(ids[j]) })
	fmt.Println("sorted:", len(ids))
}
