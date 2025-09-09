#!/bin/bash

# Vegeta load testing script for CorgiRPC

RATE=${RATE:-100}
DURATION=${DURATION:-30s}
TARGET_URL=${TARGET_URL:-http://localhost:8080/rpc}

echo "Starting Vegeta load test..."
echo "Rate: $RATE req/sec"
echo "Duration: $DURATION"
echo "Target: $TARGET_URL"

# Create request body
cat > request.json << EOF
{
    "method": "Test.Echo",
    "params": ["hello world"]
}
EOF

# Run Vegeta attack
echo "POST $TARGET_URL" | vegeta attack \
    -rate=$RATE \
    -duration=$DURATION \
    -header="Content-Type: application/json" \
    -body=request.json \
    > results.bin

# Generate report
vegeta report results.bin
vegeta report -type=json results.bin > results.json
vegeta plot results.bin > plot.html

# Convert to CSV for further analysis  
vegeta report -type=json results.bin | \
    jq -r '.latencies | to_entries[] | [.key, .value] | @csv' > results.csv

echo "Results saved to:"
echo "  - results.bin (binary)"
echo "  - results.json (JSON)"
echo "  - results.csv (CSV)"
echo "  - plot.html (HTML plot)"

# Cleanup
rm -f request.json results.bin