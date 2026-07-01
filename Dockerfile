FROM oven/bun:1
RUN apt-get update && apt-get install -y docker.io && rm -rf /var/lib/apt/lists/*
RUN groupadd -g 1001 ubuntu && \
    useradd -m -u 1001 -g ubuntu -s /bin/bash ubuntu && \
    (groupmod -g 988 docker || groupadd -g 988 docker) && \
    usermod -aG docker ubuntu

WORKDIR /app
COPY --chown=ubuntu:ubuntu . .
USER ubuntu
RUN bun install --frozen-lockfile
EXPOSE 3000
CMD ["bun", "run", "src/index.ts"]
