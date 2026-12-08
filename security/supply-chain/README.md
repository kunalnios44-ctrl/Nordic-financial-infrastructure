# Supply Chain Security

Build and release integrity guidelines for **Nordic Financial Infrastructure**.

## Controls

- Pin automation actions and base image references to explicit versions or digests.
- Require CI verification (`gofmt`, static analysis, race tests, and build checks) on changes.
- Audit dependency updates before merging into `main`.
