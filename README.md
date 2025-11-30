
# Advent of Code 2025 — Dev container (Go)

This repo provides a development container and Make targets to build and run Go-based Advent of Code solutions using Docker Compose.

Files added:

- `Dockerfile` — standard Dockerfile used to build the dev image (no special filename required).
- `docker-compose.yml` — Compose file that defines the `app` service used by the Makefile targets.
- `Makefile` — Top-level make targets to build the image, start/stop the container, open a shell, and run day-specific commands.
- `day-01/` — Example day folder with `Makefile` and `main.go` showing how to run a day's solution.

Quick start

1. (Optional) Export your UID/GID so the container runs files with the correct ownership:

```sh
export UID=$(id -u)
export GID=$(id -g)
```

2. Build the image (uses `docker compose build`):

```sh
make image
```

3. Start the dev container (detached, mounts repository):

```sh
make up
```

4. Open a shell inside the running container:

```sh
make shell
```

5. Run a day's solution from the host (calls into the running container):

```sh
# run the `run` target inside day-01
make run-day DAY=day-01

# or run an arbitrary command inside a day dir
make exec-day DAY=day-01 CMD="go run ."
```

6. Stop and remove the container:

```sh
make down
```

Notes

- `make up` will start the `app` service defined in `docker-compose.yml`. The compose file uses `UID`/`GID` environment variables (if exported) so file permissions remain friendly.
- The Makefile now drives everything through `docker compose` instead of raw `docker` commands.
- You can add `day-02`, `day-03`, ... directories, each with a `Makefile` that defines `run` to execute that day's solution.

Security / vulnerabilities: the base `golang` image may contain distro packages with CVEs over time. You can pin to a specific minor version or use slim/alpine variants and apply distro updates in the `Dockerfile` if desired.
