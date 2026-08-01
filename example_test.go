package asiatz_test

import (
	"fmt"

	"github.com/chengchuu/asiatz"
)

func ExampleShanghaiToUTC() {
	utcTime, err := asiatz.ShanghaiToUTC("08:00")
	if err != nil {
		panic(err)
	}
	fmt.Println(utcTime)
	// Output: 00:00
}

func ExampleToUTC() {
	utcTime, err := asiatz.ToUTC(5.5, "05:30")
	if err != nil {
		panic(err)
	}
	fmt.Println(utcTime)
	// Output: 00:00
}

func ExampleShanghaiDateTimeToUTC() {
	utcDateTime, err := asiatz.ShanghaiDateTimeToUTC("2026-01-01 01:01:01")
	if err != nil {
		panic(err)
	}
	fmt.Println(utcDateTime)
	// Output: 2025-12-31 17:01:01
}

func ExampleToUTCDateTime() {
	utcDateTime, err := asiatz.ToUTCDateTime(5.75, "2026-01-01 05:45:30")
	if err != nil {
		panic(err)
	}
	fmt.Println(utcDateTime)
	// Output: 2026-01-01 00:00:30
}
