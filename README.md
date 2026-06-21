# iva - A Spanish VAT calculator

This is just a very small exercise for me to have a taste of Go. It calculates
the final value after taxes using the Spanish general VAT rate of 21% by
default, but allows for setting a different rate if necessary (10%, 4% also
exist).

Some minor improvements may come in the future (but again, this is just an
exercise).

## Usage

This is as simple as:

`$ iva [-inv] [-rate int] value`

The default VAT rate is 21 (21%), but you may set a different one using the
`-rate` flag. If you want to know the price before VAT instead, the `-inv` will
tell iva to deduct the rate..

## License

iva is licensed under the MIT License. See LICENSE file for copyright and
license details.
