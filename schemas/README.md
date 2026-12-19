# JSON contracts

Each schema is a standalone JSON Schema Draft 2020-12 document. Examples use synthetic data.

| Source | Schema | Example |
| --- | --- | --- |
| `ghatop runs --json --run 11` | [runs](runs.schema.json) | [Run metadata](examples/runs.json) |
| `ghatop status --json --run 11` | [status](status.schema.json) | [Run with jobs](examples/status.json) |
| `ghatop failures --json --run 11` | [failures](failures.schema.json) | [Failed jobs](examples/failures.json) |
| `ghatop logs --failed --json --run 11` | [logs](logs.schema.json) | [Log excerpt](examples/logs.json) |
| Standard input of `--agent-command` | [notification](notification.schema.json) | [PR notification](examples/notification.json) |

The CLI commands return one object with `schema_version` set to `1`. Check the process exit status before reading stdout. An empty `runs` array is a valid result. Check `truncated` before drawing conclusions from a partial report. Run status and job outcome are independent. A running workflow can already contain failed jobs.

The notification adapter receives one line with `repo` and `failures`. This separate format contains no version field or log text. The optional [inbox example](../examples/README.md) saves a subset locally. The interactive `:context` clipboard preview is a separate UI snapshot.

Run `go test ./cmd/ghatop -run '^TestJSONSchemas$'` to compare the checked-in examples with output generated using local fixtures.
