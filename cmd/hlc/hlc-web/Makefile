APPNAME=hlc-tui

ROOTPATH=../../..
BINPATH=$(ROOTPATH)/bin/hlc

.PHONY: default install-deps build 
default: build 

build:
	mkdir -p $(BINPATH)
	for arch in amd64 arm64; \
	do \
		for platform in linux windows darwin; \
		do \
			echo "build $(APPNAME)_$${arch}_$${platform}"; \
			if [[ $$platform == "windows" ]] \
			then \
				CGO_ENABLED=0 GOOS=$${platform} GOARCH=$${arch} go build -o $(BINPATH)/$(APPNAME)_$${arch}_$${platform}.exe .; \
			else \
				CGO_ENABLED=0 GOOS=$${platform} GOARCH=$${arch} go build -o $(BINPATH)/$(APPNAME)_$${arch}_$${platform} .; \
			fi; \
		done; \
	done;
