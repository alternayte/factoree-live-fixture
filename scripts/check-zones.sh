#!/bin/sh
# Prints OK when zones.txt names each zone of the price list, and ERROR with the missing zone when not.
for zone in 1 2 3 4; do
  grep -q "^$zone " "$(dirname "$0")/zones.txt" || { echo "ERROR: zone $zone has no name"; exit 0; }
done
echo "OK"
