#!/usr/bin/env bash
# Starts Zed with the right envars so the language server understands the wasm context

GOOS=js GOARCH=wasm zed .
