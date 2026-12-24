#!/bin/bash

cd ./../../cmd/hlc/hlc-web && go run . -w localhost:8080 -k localhost:8572 -n localhost:8591 -p localhost:8551 -f localhost:8541
