#!/bin/bash

# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

# Default values
DEFAULT_SERVER="localhost:8800"
DEFAULT_RUNS=30
DEFAULT_BODY="{}"

# Function to display help message
usage() {
    echo "Usage: $0 [options] <endpoint>"
    echo
    echo "A script to time multiple pRPC calls and provide performance statistics."
    echo
    echo "Arguments:"
    echo "  <endpoint>             The pRPC endpoint to call"
    echo "                         (e.g., fleetconsole.FleetConsole.GetDeviceDimensions)."
    echo
    echo "Options:"
    echo "  -s, --server <address> The server address to call"
    echo "                         (default: $DEFAULT_SERVER)."
    echo "  -n, --runs <number>    The number of times to run the call"
    echo "                         (default: $DEFAULT_RUNS)."
    echo "  -b, --body <json>      The JSON message body to send"
    echo "                         (default: '$DEFAULT_BODY')."
    echo "  -v, --verbose          Enable verbose mode to show API responses."
    echo "  -h, --help             Display this help message and exit."
    exit 1
}

# Parse command-line arguments
VERBOSE=false
SERVER="$DEFAULT_SERVER"
RUNS="$DEFAULT_RUNS"
BODY="$DEFAULT_BODY"

while [[ "$#" -gt 0 ]]; do
    case $1 in
        -s|--server) SERVER="$2"; shift ;;
        -n|--runs) RUNS="$2"; shift ;;
        -b|--body) BODY="$2"; shift ;;
        -v|--verbose) VERBOSE=true ;;
        -h|--help) usage ;;
        *) ENDPOINT="$1" ;;
    esac
    shift
done

if [ -z "$ENDPOINT" ]; then
    echo "Error: Endpoint is a required argument."
    usage
fi

# Array to store run times
declare -a times

echo "Starting pRPC timer for $ENDPOINT on $SERVER..."
echo "Running $RUNS times..."

# Main loop
i=1
while [ $i -le $RUNS ]; do
    start_time=$(gdate +%s.%N)

    if [ "$VERBOSE" = true ]; then
        response=$(prpc call "$SERVER" "$ENDPOINT" <<< "$BODY")
        exit_code=$?
    else
        # Capture response and exit code, redirecting stderr to stdout for non-verbose
        response=$(prpc call "$SERVER" "$ENDPOINT" <<< "$BODY" 2>&1)
        exit_code=$?
    fi

    if [ $exit_code -ne 0 ]; then
        echo -e "\n\nError: API request failed with exit code $exit_code."
        echo "Response: $response"
        exit 1
    fi

    end_time=$(gdate +%s.%N)
    run_time=$(echo "$end_time - $start_time" | bc)
    times+=($run_time)

    echo "Run $i/$RUNS: ${run_time}s"

    if [ "$VERBOSE" = true ]; then
        echo "$response"
        echo "-----------------"
    fi
    i=$((i+1))
done

echo -e "\nAll runs completed."

# Calculations
total_time=0
for t in "${times[@]}"; do
    total_time=$(echo "$total_time + $t" | bc)
done

average_time=$(echo "scale=4; $total_time / $RUNS" | bc)
fastest_run=$(printf "%s\n" "${times[@]}" | sort -n | head -n1)
slowest_run=$(printf "%s\n" "${times[@]}" | sort -n | tail -n1)

# Standard Deviation
sum_sq_diff=0
for t in "${times[@]}"; do
    diff=$(echo "$t - $average_time" | bc)
    sum_sq_diff=$(echo "$sum_sq_diff + ($diff * $diff)" | bc)
done
std_dev=$(echo "scale=4; sqrt($sum_sq_diff / $RUNS)" | bc)

# Percentiles
p50_index=$(( (RUNS * 50 + 99) / 100 -1 ))
p90_index=$(( (RUNS * 90 + 99) / 100 -1 ))
p99_index=$(( (RUNS * 99 + 99) / 100 -1 ))

sorted_times=($(printf "%s\n" "${times[@]}" | sort -n))
p50=${sorted_times[$p50_index]}
p90=${sorted_times[$p90_index]}
p99=${sorted_times[$p99_index]}

# Output results
echo
echo "--- Performance Results ---"
echo "Total runs:      $RUNS"
echo "Total time:      ${total_time}s"
echo "Average time:    ${average_time}s"
echo "Standard dev:    ${std_dev}s"
echo "Fastest run:     ${fastest_run}s"
echo "Slowest run:     ${slowest_run}s"
echo "p50 (median):    ${p50}s"
echo "p90:             ${p90}s"
echo "p99:             ${p99}s"
echo "---------------------------"
