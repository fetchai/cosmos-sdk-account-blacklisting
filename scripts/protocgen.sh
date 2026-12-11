#!/usr/bin/env bash

# Regenerates the Go code of the module's protobuf definitions.
# Requires buf, protoc-gen-gocosmos and protoc-gen-grpc-gateway on the PATH.

set -eo pipefail

cd "$(dirname "$0")/.."

(cd proto && buf generate --template buf.gen.gogo.yaml)

# move the generated files to the right places
cp -r github.com/fetchai/cosmos-sdk-account-blacklisting/* ./
rm -rf github.com
