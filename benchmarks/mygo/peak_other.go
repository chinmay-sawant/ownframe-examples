//go:build !windows

package main

// peakRSSKB returns 0 off Windows: benchmarks/run.sh reads max RSS from
// /usr/bin/time there.
func peakRSSKB() uint64 { return 0 }
