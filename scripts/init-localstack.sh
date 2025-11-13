#!/bin/bash
set -e

echo "Waiting for LocalStack to be ready..."
until curl -s http://localhost:4566/_localstack/health | grep -q '"s3": "available"'; do
  sleep 1
done

echo "Creating S3 bucket..."
aws --endpoint-url=http://localhost:4566 s3 mb s3://todo-files --region us-east-1 2>/dev/null || echo "Bucket already exists"

echo "LocalStack initialization completed"
