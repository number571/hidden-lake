N=1
GC=go build
ROOPATH=..
BINPATH=$(ROOPATH)/bin

.PHONY: default build build-cli build-client move-apps remove-std clean 
default: build build-cli build-client move-apps remove-std

build: 
	for app in \
		hlk	\
		hla/hla-tcp	\
		hla/hla-tor	\
		hla/hla-udpdht \
		hla/hla-http \
		hla/hla-https \
		hla/hla-meshtastic \
		hls/hls-notifier \
		hls/hls-publisher \
		hls/hls-filesharer \
		hlh/hlh-composite \
		hlh/hlh-keyops; \
	do \
		$(GC) -o $(BINPATH)/$${app} ./$${app}; \
		for arch in amd64 arm64; \
		do \
			for platform in linux windows darwin; \
			do \
				echo "build $${app}_$${arch}_$${platform}"; \
				if [[ $$platform == "windows" ]] \
				then \
					CGO_ENABLED=0 GOOS=$${platform} GOARCH=$${arch} go build -o $(BINPATH)/$${app}_$${arch}_$${platform}.exe ./$${app}; \
				else \
					CGO_ENABLED=0 GOOS=$${platform} GOARCH=$${arch} go build -o $(BINPATH)/$${app}_$${arch}_$${platform} ./$${app}; \
				fi; \
			done; \
		done; \
	done;

build-cli: 
	for app in \
		hlk/client/hlk-cli \
		hls/hls-notifier/client/hls-notifier-cli \
		hls/hls-publisher/client/hls-publisher-cli \
		hls/hls-filesharer/client/hls-filesharer-cli; \
	do \
		$(GC) -o $(BINPATH)/cli/$$(basename "$${app}") ./$${app}; \
		for arch in amd64 arm64; \
		do \
			for platform in linux windows darwin; \
			do \
				echo "build $${app}_$${arch}_$${platform}"; \
				if [[ $$platform == "windows" ]] \
				then \
					CGO_ENABLED=0 GOOS=$${platform} GOARCH=$${arch} go build -o $(BINPATH)/cli/$$(basename "$${app}")_$${arch}_$${platform}.exe ./$${app}; \
				else \
					CGO_ENABLED=0 GOOS=$${platform} GOARCH=$${arch} go build -o $(BINPATH)/cli/$$(basename "$${app}")_$${arch}_$${platform} ./$${app}; \
				fi; \
			done; \
		done; \
	done;

build-client: 
	for app in \
		hlc/hlc-desktop; \
	do \
		echo "build $${app}"; \
		make -C $${app}; \
	done;

move-apps:
	mv $(BINPATH)/hlc/* $(BINPATH)/
	mv $(BINPATH)/hlh/* $(BINPATH)/
	mv $(BINPATH)/hla/* $(BINPATH)/
	mv $(BINPATH)/hls/* $(BINPATH)/
	mv $(BINPATH)/cli/* $(BINPATH)/
	rm -r $(BINPATH)/hla $(BINPATH)/hls $(BINPATH)/hlc $(BINPATH)/hlh $(BINPATH)/cli

remove-std:
	cd $(BINPATH) && ls | grep -xv -E ".*_.*_.*" | xargs rm -r 

clean:
	rm -f $(BINPATH)/*
