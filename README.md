# schemainfer

Reads JSONL records and infers a JSON Schema draft 2020-12 document. It unions types, tracks required keys, and keeps nested object fields.

Input lines use json.Number so integer fields widen to number only when a float appears.

```sh
go run . samples.jsonl --out schema.json
```

The output defaults to schema.json when --out is omitted. Test with `go test ./...`.
