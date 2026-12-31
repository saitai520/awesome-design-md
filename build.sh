#!/bin/bash

readonly APP=kit-design-md


go build -ldflags "-w -s" -o $APP *.go
# upx --best $APP >/dev/null
cp -rf $APP ~/bin/$APP
# GOOS=windows GOARCH=amd64 go build -ldflags "-w -s" -o /mnt/d/.go/bin/$APP.exe *.go
# GOOS=darwin GOARCH=arm64 go build -ldflags "-w -s" -o bin/$APP-xos-arm *.go
