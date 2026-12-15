ROOPATH=../../..
BINPATH=$(ROOPATH)/bin

.PHONY: default install-deps build move-apps
default: build move-apps

install-deps:
	go install github.com/fyne-io/fyne-cross@latest

build:
	mkdir -p bin
	for arch in amd64 arm64; \
	do \
		for platform in linux windows; \
		do \
			echo "build $${arch}_$${platform}"; \
			fyne-cross $${platform} -arch=$${arch} --app-id hidden.lake.client --icon images/icons/icon.png; \
			if [[ $$platform == "windows" ]] \
			then \
				mv fyne-cross/bin/$${platform}-$${arch}/hlc-desktop.exe ./bin/hlc-desktop_$${arch}_$${platform}.exe; \
			else \
				mv fyne-cross/bin/$${platform}-$${arch}/hlc-desktop ./bin/hlc-desktop_$${arch}_$${platform}; \
			fi; \
		done; \
	done;

move-apps:
	mkdir -p $(BINPATH)/hlc
	mv bin/* $(BINPATH)/hlc
