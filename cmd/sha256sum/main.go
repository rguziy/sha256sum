package main

import (
    "bufio"
    "crypto/sha256"
    "encoding/hex"
    "fmt"
    "io"
    "os"
    "path/filepath"
    "strings"
)

func hashFile(path string) (string, error) {
    f, err := os.Open(path)
    if err != nil {
        return "", err
    }
    defer f.Close()

    h := sha256.New()
    if _, err := io.Copy(h, f); err != nil {
        return "", err
    }
    return hex.EncodeToString(h.Sum(nil)), nil
}

func verifyChecksumFile(checksumPath string) error {
    f, err := os.Open(checksumPath)
    if err != nil {
        return err
    }
    defer f.Close()

    scanner := bufio.NewScanner(f)
    ok := true

    for scanner.Scan() {
        line := scanner.Text()
        parts := strings.Fields(line)
        if len(parts) != 2 {
            fmt.Printf("Invalid line: %s\n", line)
            ok = false
            continue
        }
        expectedHash := parts[0]
        filePath := parts[1]

        actualHash, err := hashFile(filePath)
        if err != nil {
            fmt.Printf("Error reading %s: %v\n", filePath, err)
            ok = false
            continue
        }

        if actualHash != expectedHash {
            fmt.Printf("%s: FAILED\n", filePath)
            ok = false
        } else {
            fmt.Printf("%s: OK\n", filePath)
        }
    }

    if !ok {
        return fmt.Errorf("some files failed verification")
    }
    return nil
}

func main() {
    if len(os.Args) != 2 {
        fmt.Fprintf(os.Stderr, "Usage:\n  %s <file>         # generate checksum\n  %s <file>.sha256  # verify checksum\n", filepath.Base(os.Args[0]), filepath.Base(os.Args[0]))
        os.Exit(1)
    }

    arg := os.Args[1]
    if strings.HasSuffix(arg, ".sha256") {
        if err := verifyChecksumFile(arg); err != nil {
            fmt.Fprintf(os.Stderr, "Verification failed: %v\n", err)
            os.Exit(1)
        }
    } else {
        sum, err := hashFile(arg)
        if err != nil {
            fmt.Fprintf(os.Stderr, "Error: %v\n", err)
            os.Exit(1)
        }
        fmt.Printf("%s  %s\n", sum, arg)
    }
}
