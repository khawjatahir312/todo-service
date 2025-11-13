#!/bin/bash
set -e

echo "Waiting for MySQL to be ready..."
until mysql -h"${MYSQL_HOST:-mysql}" -u"${MYSQL_USER:-todo}" -p"${MYSQL_PASSWORD:-todo}" -e "SELECT 1" > /dev/null 2>&1; do
  sleep 1
done

echo "Running migrations..."
mysql -h"${MYSQL_HOST:-mysql}" -u"${MYSQL_USER:-todo}" -p"${MYSQL_PASSWORD:-todo}" "${MYSQL_DATABASE:-todo}" < /migrations/000001_create_todo_items.up.sql

echo "Migrations completed successfully"
