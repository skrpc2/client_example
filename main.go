package main

import (
	"fmt"

	rycli "github.com/skrpc2/client"
)

type ip_t struct {
	Country string `json:"country"`
	Region  string `json:"region"`
	City    string `json:"city"`
}

func main() {

	client := rycli.NewClient()

	client.SetBaseURL("http://127.0.0.1:8080")

	dst := ip_t{}

	err := client.Call(nil, "/ip/location/one", "192.168.1.123", &dst)
	if err != nil {
		panic(err)
	}

	fmt.Println("dst = ", dst)

	ips := []string{"192.168.1.123", "192.168.1.124", "192.168.1.125"}
	err = client.Call(nil, "/ip/location/all", ips, &dst)
	if err != nil {
		panic(err)
	}

	fmt.Println("dst = ", dst)
}
