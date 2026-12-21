ENV=$(HOME)/.elan/env
.PHONY: default install build check
default: install build
install:
	source $(ENV) && lake exe cache get
build:
	source $(ENV) && lake build
check: build
	source $(ENV) && lake env lean Mproof.lean
