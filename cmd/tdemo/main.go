package main

import (
	"fmt"
	"time"
	"example.com/timeloc/internal/localtime"
)

func main() {
	loc := time.FixedZone("CST", 8*3600)
	fmt.Println(localtime.ParseInZone("2024-01-02 15:04:05", loc))
}
