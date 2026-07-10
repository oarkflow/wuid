package main

import (
	"encoding/json"
	"fmt"

	"github.com/oarkflow/wuid"
)

type Job struct {
	ID   wuid.ID `json:"id"`
	Name string  `json:"name"`
}

func main() {
	job := Job{ID: wuid.New(), Name: "invoice-export"}
	data, err := json.Marshal(job)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(data))

	var decoded Job
	if err := json.Unmarshal(data, &decoded); err != nil {
		panic(err)
	}
	fmt.Println(decoded.ID == job.ID)
}
