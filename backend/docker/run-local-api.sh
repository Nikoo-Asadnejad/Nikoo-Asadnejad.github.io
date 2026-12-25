#!/bin/sh
set -eu
CSRF_SECRET=$(cat /run/auth/csrf-secret)
export CSRF_SECRET
exec api
