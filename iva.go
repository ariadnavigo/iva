// See LICENSE file for copyright and license details.

package main

import (
	"flag"
	"fmt"
	"strconv"
)

func main() {
	var finalValue float64
	taxRate := flag.Int("rate", 21, "VAT Tax Rate to be used, in percentage")
	taxDeduc := flag.Bool("inv", false, "Deduct the rate instead of adding it")

	flag.Parse()

	value, _ := strconv.ParseFloat(flag.Arg(0), 64)

	if *taxDeduc == true {
		finalValue = value / (1 + float64(*taxRate)/100)
	} else {
		finalValue = value * (1 + float64(*taxRate)/100)
	}

	fmt.Println(finalValue)
}
