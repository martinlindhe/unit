# About

[![GoDoc](https://godoc.org/github.com/martinlindhe/unit?status.svg)](https://godoc.org/github.com/martinlindhe/unit)

Conversion of unit library for golang


## Installation

```
go get -u github.com/martinlindhe/unit
```


## General use

Basic usage:
```go
ft := 1 * unit.Foot
fmt.Println(ft.Feet(), "feet is", ft.Meters(), "meters")
```

To convert a variable, convert it to the unit's type first (eg Length, Speed etc):
```go
n := 2
ft := unit.Length(n) * unit.Foot
fmt.Println(ft.Feet(), "feet is", ft.Meters(), "meters")
```


## Custom units

Define a constant from an existing unit, and a function to convert back:
```go
const Parsec = unit.AstronomicalUnit * (648000 / math.Pi)

func ToParsecs(l unit.Length) float64 {
	return float64(l / Parsec)
}

fmt.Printf("8 parsecs is %.2f light years\n", (8 * Parsec).LightYears())
fmt.Printf("4 light years is %.2f parsecs\n", ToParsecs(4*unit.LightYear))
// 8 parsecs is 26.09 light years
// 4 light years is 1.23 parsecs
```


## Temperature

Cannot be used to scale directly like the other units.
Instead, use the From* functions to create a Temperature type:

```go
f := unit.FromFahrenheit(100)

fmt.Println("100 fahrenheit in celsius = ", f.Celsius())
```


## Future work

Please note the resulting precision is limited to the float64 type.
Big decimal version is being tracked in https://github.com/martinlindhe/unit/issues/3


## License

Under [MIT](LICENSE)
