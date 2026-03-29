#!/bin/bash
set -e

export APP=s3jsonapi

echo ""
echo "getting version info"
source ./VERSION
export IMAGE=$APP:$VERSION

echo "building $IMAGE..."
echo ""
/usr/local/bin/docker build -t $IMAGE .
/usr/local/bin/docker tag $IMAGE $APP:latest
echo ""
echo "done building $IMAGE"