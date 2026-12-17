GO ?= go

# Build and vet every example without linking binaries.
BUILD_P ?= 1

.PHONY: build test examples-check
build:
	$(GO) vet -p $(BUILD_P) ./...

test:
	$(GO) test -p 4 ./...

examples-check:
	python3 scripts/check-examples.py

# Every top-level folder that `make open` can walk.
EXAMPLES := $(filter-out backup scripts,$(patsubst %/,%,$(wildcard */)))

# Overlays and helpers that `make open` never walks. `desktop-cat` is a
# transparent click-through overlay, not a closable window, so run it alone:
#   go run ./desktop-cat
# The form and input demos below now live in `input-lab`; the old folders
# stay for their tests, so open skips them. Run one alone when needed:
#   go run ./login
SKIP_OPEN := desktop-cat bind forms login

# The folder named after `open`, if one was given.
OPEN_FROM := $(word 2,$(MAKECMDGOALS))

# The example named after `air`, if one was given. EXAMPLE= wins over the
# positional form, and a trailing slash is stripped:
#   make air reload
#   make air EXAMPLE=reload ARGS="-web"
AIR_FROM := $(word 2,$(MAKECMDGOALS))
AIR_EXAMPLE := $(if $(EXAMPLE),$(EXAMPLE),$(AIR_FROM))

# Open examples one window at a time, from the named folder through the last
# top-level folder:
#   make open crash              crash, then each later example, to the end
#   make open crash ARGS=-web    serve each in a browser instead
# A bare `make open` starts from the first folder. The next example opens
# after the previous window closes. Folders without Go files are skipped.
.PHONY: open
open:
	@start=0; \
	for dir in $(sort $(EXAMPLES)); do \
		if [ -z "$(OPEN_FROM)" ] || [ "$$dir" = "$(OPEN_FROM)" ]; then start=1; fi; \
		if [ $$start -eq 0 ]; then continue; fi; \
		case " $(SKIP_OPEN) " in *" $$dir "*) \
			if [ "$$dir" != "$(OPEN_FROM)" ]; then \
				echo "--- skip $$dir (run manually: go run ./$$dir)"; \
				continue; \
			fi;; \
		esac; \
		if ! ls "$$dir"/*.go >/dev/null 2>&1; then \
			echo "--- skip $$dir (no Go files)"; \
			continue; \
		fi; \
		if [ "$$($(GO) list -f '{{.Name}}' ./$$dir 2>/dev/null)" != "main" ]; then \
			echo "--- skip $$dir (not a command)"; \
			continue; \
		fi; \
		echo "==> go run ./$$dir $(ARGS)"; \
		$(GO) run ./$$dir $(ARGS) || echo "--- $$dir exited $$?"; \
	done; \
	if [ $$start -eq 0 ]; then \
		echo "make open: no folder examples/$(OPEN_FROM)"; \
		echo "examples: $(sort $(EXAMPLES))"; \
		exit 1; \
	fi

# Rebuild and restart one example on Go/template changes via air:
#   make air reload
#   make air reload ARGS="-web"
# Template-only edits keep using the in-window hot reload; air restarts the
# process for Go edits, so in-memory state resets.
.PHONY: air
air:
	@ex="$(AIR_EXAMPLE)"; \
	ex="$${ex%/}"; \
	if [ -z "$$ex" ]; then \
		echo "usage: make air <example> [ARGS=...]"; \
		echo "examples: $(sort $(EXAMPLES))"; \
		exit 1; \
	fi; \
	case " $(EXAMPLES) " in *" $$ex "*) ;; *) \
		echo "make air: no folder $$ex"; \
		echo "examples: $(sort $(EXAMPLES))"; \
		exit 1;; \
	esac; \
	if ! ls "$$ex"/*.go >/dev/null 2>&1; then \
		echo "make air: $$ex has no Go files"; \
		exit 1; \
	fi; \
	if [ "$$($(GO) list -f '{{.Name}}' ./$$ex 2>/dev/null)" != "main" ]; then \
		echo "make air: $$ex is not a command (no package main)"; \
		exit 1; \
	fi; \
	if ! command -v air >/dev/null 2>&1; then \
		echo "make air: air not found; install with:"; \
		echo "  go install github.com/air-verse/air@latest"; \
		exit 1; \
	fi; \
	mkdir -p "tmp/air-$$ex"; \
	cfg="tmp/air-$$ex.toml"; \
	args=""; \
	for a in $(ARGS); do args="$$args\"$$a\", "; done; \
	args="[$$args]"; \
	printf '%s\n' 'root = "."' 'testdata_dir = "testdata"' "tmp_dir = \"tmp/air-$$ex\"" '' '[build]' 'args_bin = '"$$args" "bin = \"./tmp/air-$$ex/main\"" "cmd = \"go build -o ./tmp/air-$$ex/main ./$$ex\"" 'delay = 1000' "entrypoint = [\"./tmp/air-$$ex/main\"]" 'exclude_dir = ["assets", "tmp", "vendor", "testdata", "build", "docs", "frontend", "dist", "node_modules", ".git"]' 'exclude_file = []' 'exclude_regex = ["_test.go"]' 'exclude_unchanged = false' 'follow_symlink = false' 'full_bin = ""' 'include_dir = []' 'include_ext = ["go", "tpl", "tmpl", "html", "css"]' 'include_file = []' 'kill_delay = "0s"' 'log = "build-errors.log"' 'poll = false' 'poll_interval = 0' 'post_cmd = []' 'pre_cmd = []' 'rerun = false' 'rerun_delay = 500' 'send_interrupt = true' 'stop_on_error = false' '' '[color]' 'app = ""' 'build = "yellow"' 'main = "magenta"' 'runner = "green"' 'watcher = "cyan"' '' '[log]' 'main_only = false' 'silent = false' 'time = false' '' '[misc]' 'clean_on_exit = true' '' '[proxy]' 'app_port = 0' 'app_start_timeout = 0' 'enabled = false' 'proxy_port = 0' '' '[screen]' 'clear_on_rebuild = false' 'keep_scroll = true' > "$$cfg"; \
	echo "==> air -c $$cfg (example $$ex $(ARGS))"; \
	air -c "$$cfg"

# `make open crash` turns crash into a second make goal, so each example
# folder needs a target of its own. This one does nothing.
.PHONY: $(EXAMPLES)
$(EXAMPLES):
	@:

# Unknown names fail with a pointer to `make open`.
%:
	@echo "make: unknown target '$@'; run 'make open <example>'" >&2; exit 1

# Run the observability dashboard with the debug endpoints on.
.PHONY: debug
debug:
	$(GO) run -tags ownframe_debug ./builder/loglens -dev -perf -debug-addr 127.0.0.1:8129
