SHELL=/bin/bash


.PHONY: install
install:
	go install go.osspkg.com/goppy/v3/cmd/goppy@latest
	goppy setup-lib

.PHONY: lint
lint:
	goppy lint

.PHONY: license
license:
	goppy license

.PHONY: tests
tests:
	goppy test

.PHONY: pre-commit
pre-commit: install license lint tests

.PHONY: ci
ci: pre-commit

