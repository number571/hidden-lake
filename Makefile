N=1

# updates in 'test-coverage-badge' block
_COVERAGE_FLOOR=_ 

# updates in 'git-code-lines' block
_CODE_LINES_FLOOR=_ 

_TEST_UTILS_PATH=./test/utils
_TEST_RESULT_PATH=./test/result

_CHECK_ERROR_FUNC=if [ $$? != 0 ]; then exit 1; fi
_GO_TEST_LIST=go list ./... | grep -vE '/(cmd|pkg/pb|examples|test/prod|test/utils)'

.PHONY: default \
	build clean \
	lint-run test-run test-prod \
	test-coverage test-coverage-view test-coverage-treemap test-coverage-badge \
	go-fmt-vet \
	git-status git-push \
	pack-project pack-project-code pack-project-docs pack-project-pkgs \
	install-deps install-deps-go install-deps-meshtastic-proto \
	check-hashsum-meshtastic-proto

default: lint-run test-run
build:
	make -C ./cmd 
clean:
	make -C ./cmd clean
	make -C ./test/prod clean

go-fmt-vet:
	go fmt ./...
	go vet ./...

### INSTALL

install-deps: install-deps-go install-deps-proto

install-deps-go:
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.1.2
	go install github.com/nikolaydubina/go-cover-treemap@v1.4.2
	go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.12

install-deps-proto: install-deps-meshtastic-proto

install-deps-meshtastic-proto:
	rm -rf build/tmp && mkdir -p build/tmp
	cd build/tmp && git clone -b v2.8.3 https://github.com/meshtastic/protobufs
	mkdir -p internal/adapters/meshtastic/pkg/pb
	protoc --proto_path=build/tmp/protobufs \
       --go_out=internal/adapters/meshtastic/pkg/pb \
       --go_opt=paths=source_relative \
	   --go_opt=Mnanopb.proto=github.com/number571/hidden-lake/internal/adapters/meshtastic/pkg/pb \
       build/tmp/protobufs/nanopb.proto \
       build/tmp/protobufs/meshtastic/*.proto

### CHECK

check-hashsum: check-hashsum-meshtastic-proto

check-hashsum-meshtastic-proto:
	cd internal/adapters/meshtastic/pkg/pb && ./sha384_check.sh

### LINT

lint-run: clean go-fmt-vet
	golangci-lint run -E "gosec,unconvert,goconst,gocyclo,err113,ineffassign,unparam,unused,bodyclose,noctx,perfsprint,prealloc,gocritic,govet,staticcheck,errcheck,errorlint,nestif,maintidx"
	$(_CHECK_ERROR_FUNC);

### TEST
# example run: make test-run N=10
# for i in {1..100}; do echo $i; go test -shuffle=on -count=1 ./...; done;

test-run:
	d=$$(date +%s); \
	for i in {1..$(N)}; do \
		echo $$i; \
		go test -cover -count=1 -shuffle=on `$(_GO_TEST_LIST)`; \
		$(_CHECK_ERROR_FUNC); \
	done; \
	echo "Build took $$(($$(date +%s)-d)) seconds";

test-prod:
	make -C ./test/prod N=$(N);

### TEST COVERAGE

test-coverage: clean
	go test -coverpkg=$(shell $(_GO_TEST_LIST) | paste -sd, -) -coverprofile=$(_TEST_RESULT_PATH)/coverage.out -count=1 `$(_GO_TEST_LIST)`
	$(_CHECK_ERROR_FUNC)

test-coverage-view:
	go tool cover -html=$(_TEST_RESULT_PATH)/coverage.out

test-coverage-treemap:
	go-cover-treemap -coverprofile=$(_TEST_RESULT_PATH)/coverage.out > $(_TEST_RESULT_PATH)/coverage_treemap.svg

test-coverage-badge: 
	$(eval _COVERAGE_FLOOR=go tool cover -func=$(_TEST_RESULT_PATH)/coverage.out | grep total: | grep -oP '([0-9])+(?=\.[0-9]+)')
	if [ `${_COVERAGE_FLOOR}` -lt 60 ]; then \
		cat $(_TEST_UTILS_PATH)/badge_coverage_template.svg | sed -e "s/{{.color}}/dc143c/g;s/{{.percent}}/`${_COVERAGE_FLOOR}`/g" > $(_TEST_RESULT_PATH)/badge_coverage.svg; \
	elif [ `${_COVERAGE_FLOOR}` -gt 80 ]; then \
		cat $(_TEST_UTILS_PATH)/badge_coverage_template.svg | sed -e "s/{{.color}}/97ca00/g;s/{{.percent}}/`${_COVERAGE_FLOOR}`/g" > $(_TEST_RESULT_PATH)/badge_coverage.svg; \
	else \
		cat $(_TEST_UTILS_PATH)/badge_coverage_template.svg | sed -e "s/{{.color}}/ff8c00/g;s/{{.percent}}/`${_COVERAGE_FLOOR}`/g" > $(_TEST_RESULT_PATH)/badge_coverage.svg; \
	fi

### GIT

git-code-lines:
	$(eval _CODE_LINES_FLOOR=git ls-files | grep -v "vendor" | grep -v "/pkg/pb" | grep ".go" | xargs wc -l | grep total | grep -oP '([0-9])+')
	cat $(_TEST_UTILS_PATH)/badge_codelines_template.svg | sed -e "s/{{.color}}/4682b4/g;s/{{.code_lines}}/`${_CODE_LINES_FLOOR}`/g" > $(_TEST_RESULT_PATH)/badge_codelines.svg; \

git-status: lint-run test-coverage test-coverage-treemap test-coverage-badge git-code-lines
	go fmt ./...
	git add .
	git status 

git-push:
	git commit -m "update"
	git push 

### PACK PROJECT

pack-project: pack-project-code pack-project-docs pack-project-pkgs

pack-project-code:
	find . -name "*.go" ! -name "*.pb.go" -exec head -n 100000 {} + > test/result/hidden-lake.txt

pack-project-docs:
	find "./cmd/" -type f -name "*.md" -exec head -n 100000 {} + > test/result/hidden-lake-docs.txt

pack-project-pkgs:
	find "$$(go list -m -f '{{.Dir}}' github.com/number571/go-peer)/pkg" -name "*.go" -exec head -n 100000 {} + > test/result/go-peer.txt
