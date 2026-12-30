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

<img src="assets/screenshots/scr-1.png"/>

## Getarch
Get the latest [Archlinux](https://archlinux.org) iso and its signature using [charm's progress bar](https://github.com/charmbracelet/bubbletea/tree/main/examples/progress-animated).

By default, the application uses `https://mirror.quantum5.ca/archlinux/iso/latest/` as mirror, \
but you can easily change it by changing the url in [`getarch.go`](https://github.com/dig1talGhost/archutil/blob/main/getarch/getarch.go):

```go
const (
       mirror  = "https://mirror.quantum5.ca/archlinux/iso/latest/"
)
```

> [!NOTE]
> - For now, the application does not verify the gpg signature of the iso by default.
> - Use `gpg --verify` to verify the signature, once downloaded.

Visit [https://archlinux.org/download/](https://archlinux.org/download/) to learn more about downloading/verifying the `archiso`.

<img src="assets/screenshots/scr-2.png"/>

## GHosTTP
Initialize a local http server and serve your static files by providing \
[Go](https://go.dev) with the absolute path to your website's directory.

View your website by visiting http://localhost:8080 in your browser. \
To stop the server, simply use `CTRL + C`.

<img src="assets/screenshots/scr-3.png"/>

## Glyph menu
Unicode symbols on the command line, built using [`huh?`](https://github.com/charmbracelet/huh):
- Use `up` and `down` arrows to navigate.
- To select/copy a glyph to your clipboard, simply tap `Enter`. 

> [!TIP]
> - Use `CTRL + C` to return to the main menu at any given moment.

<img src="assets/screenshots/scr-4.png"/>

## Password generator
Generate a random password using the following characters:
```go
abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*()
```

By default, a 16 characters password will be generated, but one can modify \
the number of characters to be generated in the function `Gen()`:

```go
func Gen() {
    passwordLength := 16
    password, err := generatePassword(passwordLength, defaultChars)
}
```

## Sysupdate 
`sysupdate` does nothing more than prompting the user to update their [Archlinux](https://archlinux.org) system using the `sudo pacman -Syu` command.

## Contributions and Development
Clone the repo:
```bash
git clone --depth=1 https://github.com/dig1talGhost/archutil.git
```

Print Make help:
```bash
make help
```

## License
This project is licensed under the **[BSD-3-CLAUSE](https://github.com/dig1talGhost/archutil/blob/main/LICENSE)** License.