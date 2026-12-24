#!/bin/bash

## node2[localhost:8080](Alice) -> node1[localhost:7070](Bob)

PUSH_FORMAT='{
    "m":"POST",
    "h":"hls-notifier",
    "p":"/msgbox?uid=0000000000000000000000",
    "b":"aGVsbG8sIHdvcmxkIQ=="
}';

curl -i -X POST "http://localhost:8572/api/network/request?friend=Bob" --data "${PUSH_FORMAT}";
echo 
