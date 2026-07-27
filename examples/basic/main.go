// Command basic demonstrates conversion from Shanghai local time to UTC.
package main

import (
	"fmt"
	"log"

	"github.com/chengchuu/asiatz"
)

func main() {
	utcTime, err := asiatz.ShanghaiToUTC("08:00")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(utcTime)
}
