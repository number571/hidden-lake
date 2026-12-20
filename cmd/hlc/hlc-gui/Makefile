APPNAME=hlc-gui
APPPATH=./cmd/hlc/$(APPNAME)

ROOTPATH=../../..
BINPATH=$(ROOTPATH)/bin/hlc

.PHONY: default install-deps build 
default: build 

install-deps:
	go install github.com/fyne-io/fyne-cross@latest

build:
	mkdir -p $(BINPATH)
	for arch in amd64 arm64; \
	do \
		for platform in linux windows; \
		do \
			echo "build $(APPNAME)_$${arch}_$${platform}"; \
			(cd ${ROOTPATH} && fyne-cross $${platform} -arch=$${arch} --name hlc-gui --app-id hidden.lake.client --icon ${APPPATH}/images/icons/icon.png ${APPPATH}); \
			if [[ $$platform == "windows" ]] \
			then \
				mv ${ROOTPATH}/fyne-cross/bin/$${platform}-$${arch}/hlc-gui.exe ${BINPATH}/hlc-gui_$${arch}_$${platform}.exe; \
			else \
				mv ${ROOTPATH}/fyne-cross/bin/$${platform}-$${arch}/hlc-gui ${BINPATH}/hlc-gui_$${arch}_$${platform}; \
			fi; \
		done; \
	done;
