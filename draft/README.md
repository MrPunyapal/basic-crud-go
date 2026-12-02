# Preliminary implementation

This directory is isolated from the future official starter. The filter parser uses only the Go standard library. Five table-driven test cases passed locally under Go 1.23.2 using GO111MODULE=off go test -v . in an isolated directory. No Laravel Go integration, migrations, web routes, UI, authentication or application tests have been run. The original PHP project's filtering semantics, including case sensitivity and published flag handling, should be verified against its tests.

Move the useful code and tests into the official application structure after scaffolding, adapt as required, and remove this draft directory.
