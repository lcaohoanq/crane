export PROFILE ?= default
export ANSIBLE_HOME := $(CURDIR)/.ansible
export ANSIBLE_REMOTE_TEMP := $(ANSIBLE_HOME)/tmp
PLAY := .venv/bin/ansible-playbook -i localhost, site.yml

.PHONY: setup syntax plan apply test
setup:
	uv venv --allow-existing
	uv pip install -r requirements.txt

syntax:
	$(PLAY) --syntax-check

plan:
	$(PLAY) --check

apply: export CRANE_TTY := $(shell tty 2>/dev/null)
apply:
	$(PLAY) --ask-become-pass

test: syntax plan
	$(MAKE) plan PROFILE=minimal

.PHONY: build test-cli
build:
	go build -o bin/crane ./cmd/crane

test-cli:
	go test ./...
