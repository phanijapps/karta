# cmd/karta

The run bridge's client binary (20): three lines of `main` over
`daemon/kartaclient`. A script's `karta` call runs it; it dials the run's
socket, prints the engine's reply, exits with its code. Built beside the
hand product by `task build:agent-jk-hand` and by the conformance driver;
the product binary's `__karta` mode is the fallback.
