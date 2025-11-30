FROM golang:latest

# Install small tooling: make, bash, git, ca-certificates
RUN apt-get update && \
    apt-get install -y --no-install-recommends make bash git ca-certificates && \
    rm -rf /var/lib/apt/lists/*

# Create non-root user to match host UID at runtime (container run will map UID)
RUN useradd -m -u 1000 dev || true

WORKDIR /workspace

# Use a simple command to keep container alive for exec-shell usage
USER dev
ENV HOME=/home/dev
ENTRYPOINT ["/bin/bash", "-c", "tail -f /dev/null"]
