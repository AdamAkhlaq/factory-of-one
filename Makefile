# One check command for everyone: people, agents and CI all run `make check`.
# The steps live in scripts/check, so this file stays a thin entry point.

# .PHONY tells make that "check" is a command to run, not a file to build.
.PHONY: check
check:
	@./scripts/check
