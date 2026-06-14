# scry
grep-like tool. Building to learn more about fast text search.

## Test data

Generate random text files for local search testing:

```sh
go run ./scripts/generate_test_data.go -out testdata/generated -files 25 -lines 2000
```

Useful options:

- `-seed 1234` makes the generated files repeatable.
- `-terms needle,scry,search` injects known terms occasionally so searches have predictable hits.
- `-min-words` and `-max-words` control line length.
