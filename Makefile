# thanks to https://www.alexedwards.net/blog/a-time-saving-makefile-for-your-go-projects

main_package = golite
binary_name = golitecc

# Change these variables as necessary.
.PHONY: generate
generate:
	@cd grammars && bash make-generate.sh && cd ..

.PHONY: build
build:
	go build -o ${binary_name} ${main_package}/${main_package}.go
	@echo "INFO: Built ${binary_name} successfully."

.PHONY: test
test: build
	@if [ -z "${target}" ]; then \
		echo "Usage: make test target=<target_triple>"; \
		exit 1; \
	fi; \
	for program_dir in benchmarks/*/; do \
        program="$$(basename "$$program_dir")"; \
        if [ ! -f "benchmarks/$$program/input" ] || \
           [ ! -f "benchmarks/$$program/output" ] || \
           [ ! -f "benchmarks/$$program/$$program.golite" ]; then \
            echo "SKIP: $$program (has no input, output, or $$program.golite)"; \
        	continue; \
        fi; \
        echo "TEST: $$program ..."; \
        "./$(binary_name)" -target="$(target)" "benchmarks/$$program/$$program.golite" -llvm-ir=reg -O1; \
        if [ ! -f "$$program.ll" ]; then \
        	echo "FAIL: $$program (compilation failed)"; \
        	continue; \
        fi; \
        lli "$$program.ll" < "benchmarks/$$program/input" > actual; \
        diff -y --suppress-common-lines actual "benchmarks/$$program/output"; \
        rm -f "$$program.ll" actual; \
	done

.PHONY: arm-comp
arm-comp: build
	@mkdir -p build
	@for program_dir in benchmarks/*/; do \
        program="$$(basename "$$program_dir")"; \
        if [ ! -f "benchmarks/$$program/input" ] || \
           [ ! -f "benchmarks/$$program/output" ] || \
           [ ! -f "benchmarks/$$program/$$program.golite" ]; then \
            echo "SKIP: $$program (has no input, output, or $$program.golite)"; \
        	continue; \
        fi; \
        echo "COMPILE: $$program ..."; \
        "./$(binary_name)" "benchmarks/$$program/$$program.golite" -target=x86_64-linux-gnu -O1; \
        if [ ! -f "$$program.s" ]; then \
        	echo "FAIL: $$program (compilation failed)"; \
        	continue; \
        fi; \
        mv "$$program.s" build; \
	done

.PHONY: arm-sync
arm-sync: arm-comp
	@if [ -z "${cnetid}" ]; then \
		echo "Usage: make arm-sync cnetid=<cnetid>"; \
		exit 1; \
	fi
	rsync -avP --delete Makefile build benchmarks "${cnetid}@wing.cs.uchicago.edu:~/cs/golite/"

.PHONY: arm-test
arm-test:
	@for s in build/*.s; do \
	    prog="$$(basename "$$s" .s)"; \
		echo "TEST: $$prog ..."; \
		gcc -o "$$prog" "$$s"; \
        ./$$prog < "benchmarks/$$prog/input" > actual; \
        diff -y --suppress-common-lines actual "benchmarks/$$prog/output"; \
	done

# ==================================================================================== #
# HELPERS
# ==================================================================================== #

# help: print this help message
.PHONY: help
help:
	 @echo 'Usage:'
	 @sed -n 's/^##//p' ${MAKEFILE_LIST} | column -t -s ':' |  sed -e 's/^/ /'

.PHONY: confirm
confirm:
	@echo -n 'Are you sure? [y/N] ' && read ans && [ $${ans:-N} = y ]

.PHONY: no-dirty
no-dirty:
	@test -z "$(git status --porcelain)"

# ==================================================================================== #
# QUALITY CONTROL
# ==================================================================================== #

## audit: run quality control checks
.PHONY: audit
audit: test
	go mod tidy -diff
	go mod verify
	test -z "$(shell gofmt -l .)"
	go vet ./...
	go run honnef.co/go/tools/cmd/staticcheck@latest -checks=all,-ST1000,-U1000 ./...
	go run golang.org/x/vuln/cmd/govulncheck@latest ./...

## test: run all tests
.PHONY: test/custom
test/custom:
	go test -v -race -buildvcs ./test/

## test/cover: run all tests and display coverage
.PHONY: test/cover
test/cover:
	@mkdir -p ./test-runs
	go test -v -race -buildvcs -coverprofile=./test-runs/coverage.out ./test/.

## test/bench/cover: run tests, benchmarks, and coverage report
.PHONY: test/bench/cover
test/bench/cover:
	@mkdir -p ./test-runs
	@echo "Running tests with coverage..."
	go test -v -race -buildvcs -coverprofile=./test-runs/coverage.out ./...
	@echo "\nRunning benchmarks..."
	go test -bench=. -benchmem -benchtime=3s ./...
	@echo "\nGenerating coverage report..."
	go tool cover -html=./test-runs/coverage.out -o=./test-runs/coverage.html
	@echo "Coverage report generated: ./test-runs/coverage.html"
	@echo "\nCoverage summary:"
	go tool cover -func=./test-runs/coverage.out | tail -1

## upgradeable: list direct dependencies that have upgrades available
.PHONY: upgradeable
upgradeable:
	@echo "Checking for Go module upgrades..."
	@go run github.com/oligot/go-mod-upgrade@latest

	@echo "Checking for ANTLR updates..."
	@if ls ./grammars/antlr* >/dev/null 2>&1; then \
		echo "ANTLR file detected. Checking the latest version..."; \
		current_version=$$(ls ./grammars/antlr-* | grep -o 'antlr-[0-9.]\+-complete.jar' | sed 's/antlr-\(.*\)-complete.jar/\1/'); \
		latest_release=$$(curl -Ls -o /dev/null -w '%{url_effective}' https://github.com/antlr/antlr4/releases/latest | awk -F'/' '{print $$NF}'); \
		echo "Current version: $$current_version"; \
		echo "Latest version: $$latest_release"; \
		if [ "$$current_version" != "$$latest_release" ]; then \
			echo "Updating ANTLR to version $$latest_release..."; \
			curl -o ./grammars/antlr-$$latest_release-complete.jar https://www.antlr.org/download/antlr-$$latest_release-complete.jar; \
			echo "ANTLR updated successfully."; \
			echo -n "Do you want to remove the old version (antlr-$$current_version-complete.jar)? [y/N]: "; \
			read ans; \
			if [ "$$ans" = "y" ] || [ "$$ans" = "Y" ]; then \
				rm -f ./grammars/antlr-$$current_version-complete.jar; \
				echo "Old version removed."; \
			else \
				echo "Old version retained."; \
			fi; \
			echo "Updating generate.sh to use the new version..."; \
			sed -i.bak "s|antlr-[0-9.]*-complete.jar|antlr-$$latest_release-complete.jar|" ./grammars/generate.sh && rm ./grammars/generate.sh.bak; \
			echo "Updated generate.sh to point to version $$latest_release."; \
		else \
			echo "ANTLR is already up-to-date."; \
		fi; \
	else \
		echo "No ANTLR file found. Skipping ANTLR check."; \
	fi

## antlr-install: will install a specific version of the ANTLR-...-.jar file.  Requires extra input 'version=x.y.z'
.PHONY: antlr-install
antlr-install:
	@if [ -z "$(version)" ]; then \
		  echo "Error: Please provide a version by running 'make antlr-install version=X.X.X'"; \
		  exit 1; \
	   fi; \
	   echo "Installing ANTLR version $(version)..."; \
	   curl -o ./grammars/antlr-$(version)-complete.jar https://www.antlr.org/download/antlr-$(version)-complete.jar && \
	   sed -i.bak "s|antlr-[0-9.]*-complete.jar|antlr-$(version)-complete.jar|" ./grammars/generate.sh && rm ./grammars/generate.sh.bak && \
	   echo "ANTLR version $(version) installed successfully and generate.sh updated."

# ==================================================================================== #
# DEVELOPMENT
# ==================================================================================== #

## tidy: tidy modfiles and format .go files
.PHONY: tidy
tidy:
	go mod tidy -v
	go fmt ./...

## run: run the  application
.PHONY: run
run: build
	@./${binary_name} --name-resolve ./benchmarks/binarytree/binarytree.golite


## compile-arm: compile target file for arm
.PHONY: compile-arm
compile-arm:
	@if [ -z "${target}" ]; then \
    		echo "Usage: make test target=<local_test_file>"; \
    		exit 1; \
    	fi; \
	./${binary_name} -S ${target}; \
	BASE_TARGET=`basename $${target}`; \
	BASE_TARGET=$${BASE_TARGET%".golite"}; \
	gcc $${BASE_TARGET}.s -g -o $${BASE_TARGET}

## qemu: compile on native arm
.PHONY: qemu
qemu:
	@if [ -z "${target}" ]; then \
		echo "Usage: make test target=<local_test_file>"; \
		exit 1; \
	fi; \
	./scripts/run-golitecc-qemu-alpine.sh ${target}
# ==================================================================================== #
# OPERATIONS
# ==================================================================================== #

## push: push changes to the remote Git repository
.PHONY: push
push: confirm audit no-dirty
	git push

## production/deploy: deploy the application to production
.PHONY: production/deploy
production/deploy: confirm audit no-dirty
	GOOS=linux GOARCH=amd64 go build -ldflags='-s' -o=/tmp/bin/linux_amd64/${binary_name} ${main_package_path}
	upx -5 /tmp/bin/linux_amd64/${binary_name}
	# Include additional deployment steps here...
