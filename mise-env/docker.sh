#!/bin/sh

# Docker CLI resolves the active context itself, while Testcontainers reads
# DOCKER_HOST directly. Export the context endpoint when the caller did not
# provide an explicit Docker host.
if [ -z "${DOCKER_HOST:-}" ] && command -v docker >/dev/null 2>&1; then
	docker_context_host="$(docker context inspect --format '{{.Endpoints.docker.Host}}' 2>/dev/null)"
	if [ -n "$docker_context_host" ]; then
		export DOCKER_HOST="$docker_context_host"
	fi
fi

unset docker_context_host
