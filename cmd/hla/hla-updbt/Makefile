GC=go build
BINPATH=../../../bin
.PHONY: default build run clean
default: build run
build:
	$(GC) -o $(BINPATH)/hla-udpbt ./cmd/hla/hla-udpbt
run:
	./$(BINPATH)/hla-udpbt
clean:
	rm -f hla-udpbt.yml $(BINPATH)/hla-udpbt
