#!/bin/bash
set -e

echo "Stopping and removing containers..."
docker compose down -v

echo " Removing local data..."
rm -rf data/*

echo "Starting fresh stack..."
docker compose up -d

echo "Waiting for services to start..."
sleep 15

echo "Creating Kafka topics..."
./scripts/create-kafka-topics.sh

echo "Dev environment ready!"
echo "Kafka: localhost:9092"
echo "MinIO: http://localhost:9001"
echo "PostgreSQL: localhost:5432/userdb"
echo "PostgreSQL: localhost:5433/catalogdb"
echo "PostgreSQL: localhost:5434/interactiondb"
echo "Cassandra: localhost:9042"
echo "ClickHouse: http://localhost:8123"
