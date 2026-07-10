package wuid_test

import (
	"fmt"
	"sort"

	"github.com/oarkflow/wuid"
)

func ExampleID() {
	id := wuid.New()
	fmt.Println(len(id.String()))
	fmt.Println(id.Version())
	// Output:
	// 22
	// 7
}

func ExampleParse() {
	id := wuid.New()
	parsed, err := wuid.Parse(id.String())
	fmt.Println(err == nil)
	fmt.Println(parsed == id)
	// Output:
	// true
	// true
}

func Example_sorting() {
	ids := []wuid.ID{wuid.New(), wuid.New(), wuid.New()}
	sort.Slice(ids, func(i, j int) bool { return ids[i].Less(ids[j]) })
	fmt.Println(len(ids))
	// Output:
	// 3
}
