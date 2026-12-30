# archutil
Simple TUI application to run linux utilities with style.

## Requirements
- Operating system: Linux
- Architecture:     amd64 / x86_64
- Go version:       At least version 1.27.0
 
## Installation
Use `curl` to download, verify and install the binary:
```bash
curl -sfL https://raw.githubusercontent.com/dig1talGhost/archutil/main/install.sh | bash
``` 
This will install the binary in your `$GOBIN` or `$GOPATH`, and does not set it up for you. \
Also, you might want to make sure the binary is executable.

## Usage
Print the current version:
```bash
archutil --version
```

Initialize TUI:
```bash
archutil
```

## Contributions and Development
Clone the repo:
```bash
git clone --depth=1 https://github.com/dig1talGhost/archutil.git
```

Use `make help` from the project's root to see all available commands. \
`Dockerfile` currently does nothing useful, but anyone is welcome to contribute if they want.

> This section needs expansion.

Please read the [Documentation](docs) to learn more about each feature / menu options. 

<img src="assets/screenshots/scr-1.png"/>