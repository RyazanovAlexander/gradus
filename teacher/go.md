The subject's part, for Go, whose toolchain is the one you can run. The course's container has no
network to download a module: a task of Go builds there in a module of its own, a `go.mod` with no
`require`, with the standard library.
`go test -race` reports a race in code that runs goroutines only when it happens while the code
runs: in a test whose goroutines run at the same time, as the code's use would.
