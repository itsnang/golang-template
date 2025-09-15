#!/bin/bash
wire "app/wire.go"
CompileDaemon -build="go build -o go-api main.go" -command="./go-api" --log-prefix=false