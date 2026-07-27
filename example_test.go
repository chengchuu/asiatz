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
