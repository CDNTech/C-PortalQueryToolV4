#!/usr/bin/env bash

# STEP 1: Determinate the required values

BUILD_TIMESTAMP=$(date '+%Y-%m-%dT%H:%M:%S')

# STEP 2: Build the ldflags

LDFLAGS=(
  "-X 'main.compileDate=${BUILD_TIMESTAMP}'"
)
echo $LDFLAGS
# STEP 3: Actual Go build process

echo going to run go build -ldflags="${LDFLAGS[*]}"

go build -ldflags="${LDFLAGS[*]}"
echo $(BUILD_TIMESTAMP) > builddate.txt
