# sha256sum

A cross-platform SHA256 checksum utility written in Go.  
Supports both checksum generation and verification, similar to GNU `sha256sum`.

## Features

- ✅ Generate SHA256 checksums for files
- ✅ Verify files against `.sha256` checksum lists
- ✅ Compatible output with standard `sha256sum`
- 🖥️ Works on Windows, Linux, macOS
- 🛠️ Minimal dependencies, fast and portable

## Usage

### Generate checksum

```bash
sha256sum <file>
```
Example:
```bash
sha256sum archive.tar
# Output: <hash>  archive.tar
```

### Verify checksum
```bash
sha256sum <file>.sha256
```
Example:
```bash
sha256sum archive.tar.sha256
# Output: archive.tar: OK
```

### Build Instructions
Use the provided `Makefile` to build for your platform:
```bash
make
```
Binaries will be placed in the `build/` directory.

To clean:
```bash
make clean
```
To list available commands:
```bash
make list
```

### Project Structure
```
sha256sum/
├── cmd/
│   └── sha256sum/
│       └── main.go
├── build/
└── Makefile
```

### License
This project is licensed under the MIT License.
