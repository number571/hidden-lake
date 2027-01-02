#!/bin/bash

cd ./../../cmd/hlc/hlc-web && go run . -w 8080 -k 8572 -n 8591 -p 8551 -f 8541
