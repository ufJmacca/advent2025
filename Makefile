
.PHONY: help image up down shell exec-day run-day start stop

COMPOSE := docker compose
SERVICE := app

help:
	@printf "Usage:\n"
	@printf "  make image           # Build the Docker image via docker compose\n"
	@printf "  make up              # Start dev container (detached, mounts repo)\n"
	@printf "  make down            # Stop and remove dev container\n"
	@printf "  make shell           # Open a shell inside the running container\n"
	@printf "  make exec-day DAY=day-01 CMD=\"make run\"  # Run arbitrary CMD in a day dir inside container\n"

image:
	$(COMPOSE) build $(SERVICE)

up:
	@echo "Starting service '$(SERVICE)' via docker compose"
	$(COMPOSE) up -d $(SERVICE)

down:
	$(COMPOSE) down --remove-orphans

shell:
	$(COMPOSE) exec $(SERVICE) /bin/bash

# Run an arbitrary command inside a day directory. Example:
# make exec-day DAY=day-01 CMD="go run ."
exec-day:
	@if [ -z "$(DAY)" ]; then echo "Please set DAY (e.g. DAY=day-01)"; exit 1; fi
	@if [ -z "$(CMD)" ]; then echo "Please set CMD (e.g. CMD=\"make run\")"; exit 1; fi
	$(COMPOSE) exec -w /workspace/$(DAY) $(SERVICE) /bin/bash -lc $(CMD)

# Convenience: call `make run` in a day dir (expects day Makefile to define `run`).
# Example: make run-day DAY=day-01
run-day:
	@if [ -z "$(DAY)" ]; then echo "Please set DAY (e.g. DAY=day-01)"; exit 1; fi
	$(COMPOSE) exec -w /workspace/$(DAY) $(SERVICE) make run

start: up
stop: down
