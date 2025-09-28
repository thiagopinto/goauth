#!/bin/bash

# Default number of users to seed
NUM_USERS=${1:-10}

# Run the seed command with the specified number of users
go run cmd/seed/main.go --num-users $NUM_USERS
