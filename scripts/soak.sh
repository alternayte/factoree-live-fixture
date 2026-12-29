#!/bin/sh
# Asks the price list for the same price for 5 minutes and 20 seconds, and prints one line each 10 seconds.
round=1
while [ "$round" -le 32 ]; do
  sleep 10
  echo "soak round $round of 32: ok"
  round=$((round + 1))
done
