COV_PATH := .

help:
	@grep -E '^[a-zA-Z_-]+:' Makefile | awk -F':' '{print $$1}' | xargs -n1 echo "make"

lint:
	uv run black --check .

format:
	uv run black .

install:
	uv venv
	uv pip install .

test:
	uv run pytest .

test-cov:
	uv run pytest --cov --cov-report=xml

clean:
	@rm -rf .venv __pycache__ .pytest_cache

ci: install test-cov lint clean

.PHONY: lint format install test test-cov clean ci help

