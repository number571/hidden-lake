#!/bin/bash

cd ./../../cmd/hlc/hlc-gui && go run . -k localhost:7572 -n localhost:7591 -p localhost:7551 -f localhost:7541
