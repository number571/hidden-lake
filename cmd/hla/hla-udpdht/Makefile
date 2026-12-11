GC=go build
BINPATH=../../../bin
.PHONY: default build run clean
default: build run
build:
	$(GC) -o $(BINPATH)/hla-udpdht ./cmd/hla/hla-udpdht
run:
	./$(BINPATH)/hla-udpdht
clean:
	rm -f hla-udpdht.yml $(BINPATH)/hla-udpdht
