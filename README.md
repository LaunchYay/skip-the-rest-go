# skip-the-rest-go

What online software costs for a team of a given size, with the maker's own page behind each price. A Go client for the free API of [Skip The Rest](https://skiptherest.com), with nothing but the standard library. No key and no account.

```sh
go get github.com/LaunchYay/skip-the-rest-go
```

```go
var client skiptherest.Client
cost, err := client.Cost(ctx, "calendly", 7, skiptherest.Monthly)
if err != nil {
	log.Fatal(err)
}
fmt.Println(cost.Name, cost.Price.Says)
for _, source := range cost.Price.SeenAt {
	fmt.Println("seen on", source.Seen, "at", source.Page)
}
```

- `Cost`: the plan a team of that size needs, the sum per month and per year, how the sum is made, and where it was seen.
- `Changes`: prices that went up or down, plans that came or went, since a day.
- `Kinds`: which [kinds of software](https://skiptherest.com/kinds) the API covers.

## Good to know

- It covers the software that small teams use, such as booking, CRM, help desks, invoicing and time tracking. A tool that isn't there gives an `*Error` that says so.
- `AMonth` and `AYear` are nil when a maker names no price. `Says` tells you why.
- A price is in the currency its maker asks for. Nothing is converted.
- Prices change. `Seen` is the day on which a price was last seen on its maker's page, so show that day with it.
- What is sent: the name of the tool, the number of people and the version of this package. The [privacy page](https://skiptherest.com/privacy) says what is kept.

The same for Rust: [skip-the-rest](https://docs.rs/skip-the-rest). MIT licence.
