#!/bin/sh
set -eu

mkdir -p /run/auth
chmod 755 /run/auth
umask 077
if [ ! -s /run/auth/private.pem ]; then
  openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out /run/auth/private.pem.tmp
  mv /run/auth/private.pem.tmp /run/auth/private.pem
fi
openssl pkey -in /run/auth/private.pem -pubout -out /run/auth/public.pem.tmp
mv /run/auth/public.pem.tmp /run/auth/public.pem
if [ ! -s /run/auth/csrf-secret ]; then
  openssl rand -hex 32 > /run/auth/csrf-secret
fi

migrate
seed
users=$(psql "$DATABASE_URL" -Atqc 'SELECT count(*) FROM users')
if [ "$users" = "0" ]; then
  if [ -n "${ADMIN_PASSWORD:-}" ]; then
    printf '%s' "$ADMIN_PASSWORD" > /run/auth/admin-password
  elif [ ! -s /run/auth/admin-password ]; then
    openssl rand -base64 24 > /run/auth/admin-password
  fi
  ADMIN_PASSWORD=$(cat /run/auth/admin-password)
  export ADMIN_PASSWORD
  bootstrap-admin
fi
# The API runs as its unprivileged app user and mounts this volume read-only.
chmod 644 /run/auth/private.pem /run/auth/public.pem /run/auth/csrf-secret
if [ -f /run/auth/admin-password ]; then
  chmod 644 /run/auth/admin-password
fi
