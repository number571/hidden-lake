GC=go build
BINPATH=../../../bin
.PHONY: default build run clean
default: build run
build:
	$(GC) -o $(BINPATH)/hla-tor ./cmd/hla/hla-tor
run:
	./$(BINPATH)/hla-tor
clean:
	rm -f hla-tor.yml $(BINPATH)/hla-tor
