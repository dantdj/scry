# scry
grep-like tool. Building to learn more about fast text search.

## Usage

Run the CLI with a path to search and the string to search for:

```sh
go run . <path> <query>
```

The path can be a file or a directory:

```sh
go run . README.md scry
go run . testdata/generated needle
```

Choose the search method with `--method` or `-m`. The only supported method
right now is `basic`:

```sh
go run . --method basic README.md scry
go run . -m basic testdata/generated needle
```

Matching lines are emitted as `<path>:<lineNumber>:<text>`.

## Test data

Generate random text files for local search testing:

```sh
go run ./scripts/generate_test_data.go -out testdata/generated -files 25 -lines 2000
```

Useful options:

- `-seed 1234` makes the generated files repeatable.
- `-terms needle,scry,search` injects known terms occasionally so searches have predictable hits.
- `-min-words` and `-max-words` control line length.

## Benchmarks

Run internal search method benchmarks:

```sh
go test -run '^$' -bench 'BenchmarkSearch' -benchmem ./...
```

For before/after comparisons, capture repeated runs and compare them with
`benchstat`:

```sh
go test -run '^$' -bench 'BenchmarkSearch' -benchmem -count=10 ./... > old.txt
go test -run '^$' -bench 'BenchmarkSearch' -benchmem -count=10 ./... > new.txt
benchstat old.txt new.txt
```
