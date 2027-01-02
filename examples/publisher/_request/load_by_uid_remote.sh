#!/bin/bash

echo "<Bob's side>"
go run ./../../cmd/hls/hls-publisher/client/hls-publisher-cli -s 7070 -f Alice -r on -d load-by-uid -a "$1"
