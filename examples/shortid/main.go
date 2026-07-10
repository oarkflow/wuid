package main

import (
	"fmt"
	"os"

	"github.com/oarkflow/wuid"
)

func main() {
	// In production, assign this from deployment metadata, Kubernetes ordinal,
	// or WUID_WORKER_ID. The worker ID must be globally unique in your fleet.
	_ = os.Setenv(wuid.DefaultWorkerIDEnv, "17")

	flake, err := wuid.NewFlakeFromEnv("")
	if err != nil {
		panic(err)
	}

	id, err := flake.New()
	if err != nil {
		panic(err)
	}
	fmt.Println(id.String())
	fmt.Println(id.WorkerID())
	fmt.Println(id.Sequence())
}
