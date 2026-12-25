N=1
GC=go build
ROOPATH=..
BINPATH=$(ROOPATH)/bin

.PHONY: default build build-cli build-client move-apps clean 
default: build build-cli build-client move-apps

build: 
	mkdir -p $(BINPATH)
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
	mkdir -p $(BINPATH)
	for app in \
		hlk/client/hlk-cli \
		hls/hls-notifier/client/hls-notifier-cli \
		hls/hls-publisher/client/hls-publisher-cli \
		hls/hls-filesharer/client/hls-filesharer-cli; \
	do \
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
	mkdir -p $(BINPATH)
	for app in \
		hlc/hlc-gui  \
		hlc/hlc-tui  \
		hlc/hlc-web; \
	do \
		echo "build $${app}"; \
		make build -C $${app}; \
	done;

move-apps:
	-mv $(BINPATH)/hlc/* $(BINPATH)/ ; rm -r $(BINPATH)/hlc
	-mv $(BINPATH)/hlh/* $(BINPATH)/ ; rm -r $(BINPATH)/hlh
	-mv $(BINPATH)/hla/* $(BINPATH)/ ; rm -r $(BINPATH)/hla
	-mv $(BINPATH)/hls/* $(BINPATH)/ ; rm -r $(BINPATH)/hls
	-mv $(BINPATH)/cli/* $(BINPATH)/ ; rm -r $(BINPATH)/cli

clean:
	rm -f $(BINPATH)/*
