#!/bin/bash

cd ./../../cmd/hlc/hlc-gui && go run . -k localhost:8572 -n localhost:8591 -p localhost:8551 -f localhost:8541
