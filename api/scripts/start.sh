#!/bin/sh
# Runs pending migrations, then hands the process over to the server.
# Set RUN_MIGRATIONS=false to skip when another step owns schema changes.
set -eu

if [ "${RUN_MIGRATIONS:-true}" = "true" ]; then
	attempt=0
	until migrate -path /migrations -database "${DATABASE_URL}" up; do
		attempt=$((attempt + 1))
		if [ "${attempt}" -ge 10 ]; then
			echo "migrations failed after ${attempt} attempts" >&2
			exit 1
		fi
		echo "migrations failed, retrying (${attempt}/10)" >&2
		sleep 3
	done
fi

exec /server
