#!/bin/sh
# בונה את DesertFox.exe מהגרסה הנוכחית של המשחק. צריך Go מותקן.
set -e
cd "$(dirname "$0")"
cp ../fox-game/index.html index.html
go run github.com/tc-hib/go-winres@v0.3.3 simply --arch amd64 --icon ../fox-game/icon-512.png --manifest gui \
  --product-name "Desert Fox" --file-description "Desert Fox" --product-version 1.0.0.0 --file-version 1.0.0.0
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -H windowsgui" -o DesertFox.exe .
