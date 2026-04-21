# iva - A Spanish VAT calculator

This is just a very small exercise for me to have a taste of Go. It calculates
the final value after taxes using the Spanish general VAT rate of 21% by
default, but allows for setting a different rate if necessary (10%, 4% also exist).

Some minor improvements that may come in the future (but again, this is just an
exercise) are: a mode to calculate the value _before_ taxes from a final price.

## Usage

This is simple as:

```console
 iva [-rate int] value
```

## Contributing

Patches and discussion are welcome at [my catch-all mailing list][pubinb-ml].
If you are not familiar with the Git email patch workflow,
[git-send-email.io][git-mail-web] is a great resource that walks you through the
basics.

## License

iva is licensed under the MIT License. See LICENSE file for copyright and
license details.

[pubinb-ml]: https://lists.sr.ht/~ariadna/public-inbox

[git-mail-web]: https://git-send-email.io/
