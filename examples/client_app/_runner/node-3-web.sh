#!/bin/bash

cd ./../../cmd/hlc/hlc-web && go run . -w 6060 -k 6572 -n 6591 -p 6551 -f 6541
