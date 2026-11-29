package main

import "testing"

func TestParseVTTDedupsRollingCaptions(t *testing.T) {
	in := `WEBVTT
Kind: captions
Language: en

00:00:12.400 --> 00:00:14.390 align:start position:0%

Hey<00:00:12.500><c> everyone.</c>

00:00:14.390 --> 00:00:14.400 align:start position:0%
Hey everyone.


00:00:14.400 --> 00:00:16.590 align:start position:0%
Hey everyone.
I<00:00:14.500><c> promise</c>

00:01:02.000 --> 00:01:03.000 align:start position:0%
I promise
next minute
`
	want := "[00:12] Hey everyone. I promise \n[01:02] next minute"
	if got := parseVTT(in); got != want {
		t.Fatalf("got %q\nwant %q", got, want)
	}
}
