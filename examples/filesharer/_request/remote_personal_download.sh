#!/bin/bash

echo "<Alice's side>"
go run ./../../cmd/hls/hls-filesharer/client/hls-filesharer-cli -s 8541 -t personal -f Bob -d download -a image.jpg
