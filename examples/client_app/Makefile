.PHONY: default clean 
	run-node-1-tui run-node-2-tui run-node-3-tui 
	run-node-1-gui run-node-2-gui run-node-3-gui
	run-node-1-web run-node-2-web run-node-3-web
default: clean
clean:
	make clean -C production
	make clean -C routing
	make clean -C simple

run-node-1-tui:
	./_runner/node-1-tui.sh
run-node-2-tui:
	./_runner/node-2-tui.sh
run-node-3-tui:
	./_runner/node-3-tui.sh

run-node-1-gui:
	./_runner/node-1-gui.sh
run-node-2-gui:
	./_runner/node-2-gui.sh
run-node-3-gui:
	./_runner/node-3-gui.sh

run-node-1-web:
	./_runner/node-1-web.sh
run-node-2-web:
	./_runner/node-2-web.sh
run-node-3-web:
	./_runner/node-3-web.sh
