.PHONY: default clean run-node-1 run-node-2
default: clean 
clean:
	make -C ./production clean
	make -C ./routing clean
	make -C ./simple clean

run-node-1:
	./_runner/node1.sh
run-node-2:
	./_runner/node2.sh
