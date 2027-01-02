ROOPATH=./../../..
USB_GID := $(shell stat -c '%g' /dev/ttyUSB0 2>/dev/null || echo 20)

.PHONY: default run clean stop
default: run 
run:
	docker-compose build
	USB_GID=$(USB_GID) docker-compose up
stop:
	docker-compose down 
	docker-compose rm -f
