#!/bin/bash

# CorgiRPC Benchmark Scripts

# Basic load test with hey tool
benchmark_hey() {
    echo "Running benchmark with hey..."
    hey -n 10000 -c 100 -m POST \
        -H "Content-Type: application/json" \
        -d '{"method":"Test.Echo","params":["hello"]}' \
        http://localhost:8080/rpc
}

# Load test with wrk
benchmark_wrk() {
    echo "Running benchmark with wrk..."
    wrk -t4 -c100 -d30s --script=rpc_test.lua http://localhost:8080/rpc
}

# Go benchmark test
benchmark_go() {
    echo "Running Go benchmark tests..."
    go test -bench=. -benchmem ./...
}

# Memory profiling
profile_memory() {
    echo "Running memory profile..."
    go test -bench=. -memprofile=mem.prof ./...
    go tool pprof mem.prof
}

# CPU profiling
profile_cpu() {
    echo "Running CPU profile..."
    go test -bench=. -cpuprofile=cpu.prof ./...
    go tool pprof cpu.prof
}

# Run all benchmarks
run_all() {
    echo "Starting comprehensive benchmark suite..."
    benchmark_go
    benchmark_hey
    benchmark_wrk
}

case "$1" in
    "hey") benchmark_hey ;;
    "wrk") benchmark_wrk ;;
    "go") benchmark_go ;;
    "mem") profile_memory ;;
    "cpu") profile_cpu ;;
    "all") run_all ;;
    *) echo "Usage: $0 {hey|wrk|go|mem|cpu|all}" ;;
esac