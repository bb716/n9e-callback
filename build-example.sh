#!/bin/bash

echo "> go build"
go1.24 build -o bin/n9e-callback main.go

echo "> image build $1"
docker build -t registry.eeo-inc.com/devops/n9e-callback:$1 .

echo "> image push $1"
docker push registry.eeo-inc.com/devops/n9e-callback:$1