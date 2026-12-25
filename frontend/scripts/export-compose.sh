#!/bin/sh
set -eu
npm run build
# Replace the served export only after the new build succeeds.
find /site -mindepth 1 -maxdepth 1 -exec rm -rf {} +
cp -a out/. /site/
