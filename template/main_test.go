package main

import "testing"

// Minimal test template: each test uses a single static input -> expected output
type testCase struct{
    in string
    want int
}

func TestPart1(t *testing.T) {
    tc := testCase{in: "1abc2", want: 12}
    got := Part1(tc.in)
    if got != tc.want {
        t.Fatalf("Part1(%q) = %d; want %d", tc.in, got, tc.want)
    }
}

func TestPart2(t *testing.T) {
    tc := testCase{in: "two1nine", want: 29}
    got := Part2(tc.in)
    if got != tc.want {
        t.Fatalf("Part2(%q) = %d; want %d", tc.in, got, tc.want)
    }
}
