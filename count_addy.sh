#!/bin/bash

# Input file containing Ethereum addresses
INPUT_FILE="addresses.txt"

# Check if the input file exists
if [[ ! -f $INPUT_FILE ]]; then
    echo "Error: File '$INPUT_FILE' not found."
    exit 1
fi

# Count and sort the occurrences
sort "$INPUT_FILE" | uniq -c | sort -nr > address_counts.txt

echo "Address counts have been saved to 'address_counts.txt'."