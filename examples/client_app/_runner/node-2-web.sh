#!/bin/bash

cd ./../../cmd/hlc/hlc-web && go run . -w localhost:7070 -k localhost:7572 -n localhost:7591 -p localhost:7551 -f localhost:7541
