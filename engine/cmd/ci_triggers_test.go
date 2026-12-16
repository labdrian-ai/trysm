package main

import (
	"os"
	"strings"
	"testing"
)

// A commit of a pull request runs CI once: a push starts it on main alone, and a branch is tested by its pull
// request (trysm-efficiency-11).
func TestCIStartsOnPullRequestsAndOnPushesToMainAlone(t *testing.T) {
	raw, err := os.ReadFile("../../.github/workflows/ci.yml")
	if err != nil {
		t.Fatal(err)
	}
	const triggers = `
on:
  push:
    branches:
      - main
  pull_request:
    branches:
      - "**"

jobs:
`
	if !strings.Contains(string(raw), triggers) {
		t.Errorf("ci.yml does not start on pull requests and on pushes to main alone, want these triggers:%s", triggers)
	}
}
