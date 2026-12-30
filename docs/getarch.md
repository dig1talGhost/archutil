# getarch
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

<img src="https://github.com/dig1talGhost/archutil/blob/main/assets/screenshots/scr-2.png"/>