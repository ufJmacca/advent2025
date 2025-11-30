
# Advent of Code 2025 — Dev container (Go)

This repo provides a development container and Make targets to build and run Go-based Advent of Code solutions using Docker Compose.

Key files

- `Dockerfile` — dev image used to run Go and common tooling.
- `docker-compose.yml` — defines the `app` service that mounts the repo and receives environment from `.env`.
- `Makefile` — orchestrates build/start/stop/shell and per-day commands (`new-day`, `run-day`, `exec-day`).
- `template/` — scaffold used by `make new-day` (includes `main.go`, `main_test.go`, `Makefile`, and `go.mod`).

Quick start

1. Build the image (UID/GID are set automatically for the build invocation):

```sh
make image
```

2. Start the dev container (detached, mounts repository):

```sh
make up
```

3. Open a shell inside the running container:

```sh
make shell
```

Per-day workflow

- Create a new day scaffold from `template/`:

```sh
make new-day DAY=day-02
```

This copies `template/` → `day-02/` and replaces `__DAY__` placeholders. The replacement uses `perl` (available by default on macOS and many Linux distros).

- Run the day's `run` target (expects a per-day `Makefile` with `run` defined):

```sh
make run-day DAY=day-02
```

- Run an arbitrary command inside a day directory:

```sh
make exec-day DAY=day-02 CMD="go run ."
```

Environment and input fetching

- A `.env` file at the repo root is used by `docker-compose.yml`. It contains two keys used by the template code:
	- `INPUT_URL` — base URL for inputs (e.g. `https://adventofcode.com/2025/day/`). The template program will append the day number and `/input`.
	- `SESSION_COOKIE` — your session cookie string (e.g. `session=abcd...`). **Do not commit real cookies to a public repo.**

- `template/main.go` fetches the day's input at runtime by constructing `INPUT_URL + "/<day>/input"`. It determines the day number from the working directory name (e.g. `day-02`).

Testing

- Each template/new-day folder contains a minimal `go.mod` so `go test` works inside that directory. To run tests in the template or a day folder:

```sh
make exec-day DAY=template CMD="go test ./..."
# or inside the folder
cd day-02 && go test ./...
```

Security & notes

- `make up` and `make image` automatically inject your host `UID` and `GID` into the single Docker Compose invocation so files created by the container are owned by your host user. You can still override them on the command line:

```sh
UID=1234 GID=1234 make up
```

- Be careful not to commit `.env` with live session cookies. It's recommended to add `.env` to `.gitignore` and keep a `.env.example` with placeholders.
