.PHONY: default clean request-node1 request-node2
default: clean 
clean:
	make -C ./production clean
	make -C ./routing clean
	make -C ./simple clean

request-test-1:
	./_request/node1.sh
request-test-2:
	./_request/node2.sh
