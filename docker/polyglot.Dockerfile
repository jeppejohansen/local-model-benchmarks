FROM ubuntu:24.04

ENV DEBIAN_FRONTEND=noninteractive

RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    cargo \
    cmake \
    curl \
    default-jdk \
    g++ \
    git \
    golang-go \
    gradle \
    make \
    nodejs \
    npm \
    python3 \
    python3-pip \
    python3-pytest \
    rustc \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /work
