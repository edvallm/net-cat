#!/usr/bin/env bash
go test -p 1 -v -coverprofile=cover.out ./...
go tool cover -html=cover.out -o coverage.html
go tool cover -func=cover.out
