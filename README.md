# iva - A Spanish VAT calculator

This is just a very small exercise for me to have a taste of Go. It calculates
the final value after taxes using the Spanish general VAT rate of 21% by
default, but allows for setting a different rate if necessary (10%, 4% also
exist).

Some minor improvements that may come in the future (but again, this is just an
exercise) are: a mode to calculate the value _before_ taxes from a final price.

## Usage

This is simple as:

`$ iva [-rate int] value`

## License

iva is licensed under the MIT License. See LICENSE file for copyright and
license details.
