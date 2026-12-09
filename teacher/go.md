The subject's part, for Go, whose toolchain is the one you can run. A task of Go has a `go.mod` of
its own with no `require`, and uses only the standard library: the sandbox downloads no module.
Code that runs goroutines is checked with `go test -race`: the race detector reports only a race
that happens while the code runs, so the test that checks it makes the goroutines run at the same
time, as the code's use would.
