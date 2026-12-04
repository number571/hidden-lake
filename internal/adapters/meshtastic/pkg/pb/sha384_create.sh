#!/bin/bash

find . -type f ! -name "SHA384SUMS" -exec sha384sum {} + > SHA384SUMS
