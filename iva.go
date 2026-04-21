// See LICENSE file for copyright and license details.

package main

import (
	"flag"
	"fmt"
	"strconv"
)

func main() {
	taxRate := flag.Int("rate", 21, "VAT Tax Rate to be used, in percentage")

	flag.Parse()

	value, _ := strconv.ParseFloat(flag.Arg(0), 64)
	taxedValue := value * (1 + float64(*taxRate)/100)

	fmt.Println(taxedValue)
}
