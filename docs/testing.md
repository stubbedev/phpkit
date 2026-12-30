# Testing

The tests run in the image of `docker/Dockerfile`: Go, and PHP with the
extensions the builtin stubs describe, installed with PIE. `internal/soundness`
calls every builtin function there and checks its result against the inferred
type. `testdata/absent.txt` in that package lists the builtins the image lacks.
It also boots an app of every framework and test library that `plugins`
describes and compares each value with what the plugin says of it;
`testdata/unrunframeworks.txt` lists the assignments no run reached.
`just in-image` runs any other command in the image.

Outside the image `go test` skips that package. The comparison tests run each
PHP named in `PHP_TOKENIZERS`, separated by `;`; without the corpus or a PHP
they skip locally and fail in CI:

```sh
PHP_TOKENIZERS='php;docker run --rm -i -v /tmp:/tmp:ro php:7.4-cli php' go test ./lexer ./parser
```
