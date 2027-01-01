#!/bin/bash

cd ./../../cmd/hlc/hlc-web && go run . -w localhost:6060 -k localhost:6572 -n localhost:6591 -p localhost:6551 -f localhost:6541
