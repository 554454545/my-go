#!/usr/bin/env bash
set -eu
cd "$(dirname "$0")"
topics="$HOME/software/kafka_2.13-4.4.0/bin/kafka-topics.sh"
for spec in go-quickstart:1 go-02-events:1 go-03-partition:3 go-04-group:3 go-05-offset:1 go-06-async:1 go-07-key:3 go-08-retry:1 go-08-dlq:1; do
  "$topics" --bootstrap-server 127.0.0.1:9092 --create --if-not-exists \
    --topic "${spec%:*}" --partitions "${spec#*:}" --replication-factor 1
done
