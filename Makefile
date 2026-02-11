# thanks to https://www.alexedwards.net/blog/a-time-saving-makefile-for-your-go-projects

# Change these variables as necessary.
main_package_path = golite/golite.go
binary_name = golitecc

# ==================================================================================== #
# HELPERS
# ==================================================================================== #

## help: print this help message
.PHONY: help
help:
	@echo 'Usage:'
	@sed -n 's/^##//p' ${MAKEFILE_LIST} | column -t -s ':' |  sed -e 's/^/ /'

.PHONY: confirm
confirm:
	@echo -n 'Are you sure? [y/N] ' && read ans && [ $${ans:-N} = y ]

.PHONY: no-dirty
no-dirty:
	@test -z "$(shell git status --porcelain)"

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
.PHONY: test
test:
	go test -v -race -buildvcs ./...

## test/cover: run all tests and display coverage
.PHONY: test/cover
test/cover:
	go test -v -race -buildvcs -coverprofile=/tmp/coverage.out ./...
	go tool cover -html=/tmp/coverage.out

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


## generate: will generate the models for the golite language using the last installed version of the antlr.jar
.PHONY: generate
generate:
	@echo "Running generate.sh to regenerate lexer and parser files..."
	@java -Xmx500M -cp "./grammars/antlr-4.11.1-complete.jar:$CLASSPATH" org.antlr.v4.Tool -Dlanguage=Go -no-visitor -package lexer -o ./lexer ./grammars/GoliteLexer.g4
	@mv ./lexer/grammars/* ./lexer
	@java -Xmx500M -cp "./grammars/antlr-4.11.1-complete.jar:$CLASSPATH" org.antlr.v4.Tool -Dlanguage=Go -no-visitor -package parser -lib ./lexer -o ./parser ./grammars/GoliteParser.g4
	@mv ./parser/grammars/* ./parser
	@rmdir ./lexer/grammars
	@rmdir ./parser/grammars
	@echo "Lexer and parser generation completed successfully."

# ==================================================================================== #
# DEVELOPMENT
# ==================================================================================== #

## tidy: tidy modfiles and format .go files
.PHONY: tidy
tidy:
	go mod tidy -v
	go fmt ./...

## build: build the application
.PHONY: build
build:
	# Include additional build steps, like TypeScript, SCSS or Tailwind compilation here...
#	go build -o golitecc golite/golite.go
	go build -o=golitecc ${main_package_path}

## run: run the  application
.PHONY: run
run: build
	/tmp/bin/${binary_name}

## run/live: run the application with reloading on file changes
.PHONY: run/live
run/live:
	go run github.com/cosmtrek/air@v1.43.0 \
	    --build.cmd "make build" --build.bin "/tmp/bin/${binary_name}" --build.delay "100" \
	    --build.exclude_dir "" \
	    --build.include_ext "go, tpl, tmpl, html, css, scss, js, ts, sql, jpeg, jpg, gif, png, bmp, svg, webp, ico" \
	    --misc.clean_on_exit "true"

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
