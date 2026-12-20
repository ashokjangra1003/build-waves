# Build Waves

Arrange dependent build steps into groups that can run in parallel.

**Go 1.22+** · Standard library · Topological sorting

## Run it

```sh
go run . < example.json
go test ./...
```

The example covers parallel prerequisites. To try your own data, send one JSON object to standard input.

```json
{"needs":{"lint":[],"test":[],"ship":["test","lint"]}}
```

The result is written to standard output.

```json
[["lint","test"],["ship"]]
```

## How it works

Keys are step names and each value lists prerequisite steps. Kahn’s algorithm removes ready nodes one wave at a time. Sorting names within each wave keeps output stable. Unknown prerequisites and cycles are errors.

Read [the implementation](waves.go) and [the test cases](waves_test.go) together. The tests also cover a dependency cycle and a missing prerequisite. Invalid input produces a message on standard error and a nonzero exit status.

## Try extending it

Estimate the wall-clock time using per-step durations.
