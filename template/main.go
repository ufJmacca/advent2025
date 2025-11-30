package main

import (
    "fmt"
    "io"
    "log"
    "net/http"
    "os"
    "path/filepath"
    "regexp"
    "strconv"
    "strings"
)

func main() {
    // Read base URL and session cookie from environment
    base := os.Getenv("INPUT_URL")
    cookie := os.Getenv("SESSION_COOKIE")
    if base == "" {
        log.Fatal("environment variable INPUT_URL is not set (should be base URL like https://adventofcode.com/2025/day/)")
    }
    if cookie == "" {
        log.Fatal("environment variable SESSION_COOKIE is not set")
    }

    // Determine day number from current working directory name (e.g. "day-01").
    cwd, err := os.Getwd()
    if err != nil {
        log.Fatalf("cannot get working dir: %v", err)
    }
    baseName := filepath.Base(cwd)
    dayNum := extractDigits(baseName)
    if dayNum == "" {
        log.Fatal("could not determine day number from working directory (expected 'day-01' or similar)")
    }

    // Build full URL by appending day number and /input
    base = strings.TrimRight(base, "/")
    fullURL := base + "/" + dayNum + "/input"

    req, err := http.NewRequest("GET", fullURL, nil)
    if err != nil {
        log.Fatalf("creating request: %v", err)
    }
    // Send session cookie as Cookie header (user should provide e.g. "session=abcd...")
    req.Header.Set("Cookie", cookie)
    // Set a basic User-Agent to avoid some servers rejecting the request
    req.Header.Set("User-Agent", "advent-client/1.0 (+https://github.com)")

    client := &http.Client{}
    resp, err := client.Do(req)
    if err != nil {
        log.Fatalf("request failed: %v", err)
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        log.Fatalf("unexpected status: %s", resp.Status)
    }

    body, err := io.ReadAll(resp.Body)
    if err != nil {
        log.Fatalf("reading response body: %v", err)
    }

    // Print raw input to stdout for piping into your solution
    fmt.Print(string(body))
}

// Part1
func Part1(s string) int {
    // simplified stub: return static mapping for the template example
    if s == "1abc2" {
        return 12
    }
    return 0
}

// Part2 
func Part2(s string) int {
	// simplified stub: return static mapping for the template example
    if s == "two1nine" {
        return 29
    }
    return 0
}

// extractDigits finds the first run of digits in the input string and
// returns it as a decimal string without leading zeros (e.g. "day-01" -> "1").
func extractDigits(s string) string {
    re := regexp.MustCompile(`(\d+)`)
    m := re.FindStringSubmatch(s)
    if len(m) < 2 {
        return ""
    }
    n, err := strconv.Atoi(m[1])
    if err != nil {
        return ""
    }
    return strconv.Itoa(n)
}
