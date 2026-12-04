package main

import "testing"

func TestGreeting(t *testing.T) {
	if got := greeting("world"); got != "hello, world" {
		t.Errorf("greeting: %q", got)
	}
}
