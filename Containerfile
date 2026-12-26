# Containerfile for bluefin-cli integration testing
# Using Fedora as base since bluefin-cli is designed for Fedora-based systems

# Builder stage - install Go and dependencies first (cached)
# Pin fedora:45 — the fedora:46 image's rawhide repo serves fc45-built
# packages whose signatures no longer match the image keyring, breaking
# `dnf install` (tuna-os/bluefin-cli#167; same defect as wootc#135,
# protota#226). Re-bump once the upstream image is fixed.
FROM registry.fedoraproject.org/fedora:45@sha256:d6fed9d867dfa666f09fb8b1a2447b8e80bc63fefd59c6b2e1860232f19605e3 AS builder

# Install Go and build dependencies (this layer is cached unless Fedora updates)
RUN dnf install -y golang git && dnf clean all

# Set GOTOOLCHAIN to auto to allow downloading newer Go if needed
# Enable checksum database for toolchain download
ENV GOTOOLCHAIN=auto
ENV GOSUMDB=sum.golang.org

WORKDIR /app

# Copy go.mod and go.sum first for better caching of dependencies
COPY go.mod go.sum ./
RUN go mod download

# Now copy source and build (only this layer rebuilds when code changes)
COPY . .
RUN go build -o bluefin-cli

# Test stage - set up base environment first (cached)
FROM registry.fedoraproject.org/fedora:46@sha256:9da8589fd494ebcba4c2d283dedb6cdaa5108dea9c81e19085e050d31a94cf01

# Install runtime dependencies for testing (cached layer)
RUN dnf install -y bash zsh fish curl git grep findutils coreutils && dnf clean all

# Create test user with home directory (cached layer)
RUN useradd -m -s /bin/bash testuser && \
    mkdir -p /home/testuser/.config/fish

# Set up test environment as testuser (cached layer)
USER testuser
WORKDIR /home/testuser
RUN touch ~/.bashrc ~/.zshrc ~/.config/fish/config.fish

# Switch back to root to copy files
USER root

# Copy built binary (only rebuilds when binary changes)
COPY --from=builder /app/bluefin-cli /usr/local/bin/bluefin-cli

# Copy test script (only rebuilds when test script changes)
COPY test-container.sh /usr/local/bin/test-container.sh
RUN chmod +x /usr/local/bin/test-container.sh

# Switch back to testuser for running tests
USER testuser
WORKDIR /home/testuser

# Run comprehensive tests
CMD ["/usr/local/bin/test-container.sh"]
