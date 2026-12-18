#!/usr/bin/env bash
# Trial only: opens windows of many sizes, each in a process of its own.
go build -o winprobe ./cmd/winprobe 2>/dev/null || exit 1
go test -vet=off -tags uitest -c -o internal/app/app.test ./internal/app 2>/dev/null || exit 1
say() { echo "$1: exit $2 | $(grep -hE 'SCREEN|LIVED' "$3" | tr '\n' ' ')$(grep -ohE 'frame=.*' "$3")"; }
for how in hidden shown; do
  for size in "64 64" "1000 600" "1024 677" "1024 768" "1100 600" "1000 900" "1440 900"; do
    for i in 1 2 3; do ./winprobe $size $how > one.log 2>&1; say "$how $size" $? one.log; done
  done
done
cd internal/app || exit 1
for i in 1 2 3; do ./app.test -test.run 'TestApplicationStartsAndCloses$' -test.timeout 2m > one.log 2>&1; say "the app" $? one.log; done
exit 0
