# Password generator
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