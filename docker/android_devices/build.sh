#!/bin/sh -x
date=$(/bin/date +"%Y-%m-%d_%H-%M")
IMAGE=android_docker

if [ "$1" = "-n" ]; then
  cache="--no-cache=true"
  shift
else
  cache="--no-cache=false"
fi


/usr/bin/docker build $cache -t ${IMAGE}:$date .
/usr/bin/docker tag ${IMAGE}:$date ${IMAGE}:latest
exit 0
