# Carbon Shift

Estimate the emissions difference from shifting equal work between hours.

**Go 1.22+** · Standard library · Weighted sums

## Run it

```sh
go run . < example.json
go test ./...
```

The example covers deferring a batch. To try your own data, send one JSON object to standard input.

```json
{"before":[8,2],"after":[2,8],"intensity":[600,100]}
```

The result is written to standard output.

```json
3000
```

## How it works

Before and after are integer kWh arrays. Supply one intensity in grams of CO₂ equivalent per kWh for each hour. Both schedules must use equal total energy. Positive savings mean the new timing lowers modelled emissions. This simplified model assumes unchanged grid intensity.

Read [the implementation](savings.go) and [the test cases](savings_test.go) together. The tests also cover a worse schedule and unequal workloads. Invalid input produces a message on standard error and a nonzero exit status.

## Try extending it

Limit the work that can move into any hour.
