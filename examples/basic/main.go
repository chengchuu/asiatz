// Command basic demonstrates clock-time and date-time conversion from Shanghai local time to UTC.
package main

import (
	"fmt"
	"log"

	"github.com/chengchuu/asiatz"
)

func main() {
	utcDateTime, err := asiatz.ShanghaiDateTimeToUTC("2026-01-01 01:01:01")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(utcDateTime)

	utcTime, err := asiatz.ShanghaiToUTC("08:00")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(utcTime)
}
