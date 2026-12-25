<?php

use Illuminate\Support\Str;

$read = [];
set_error_handler(static function (int $level, string $message) use (&$read): bool {
    $read[] = $message;

    return true;
});
try {
    $held = Str::isMatch(['/^b/', '/^a/'], 'abc')
        && Str::isMatch(new ArrayIterator(['/^a/']), 'abc')
        && Str::isMatch('/^a/', 'abc')
        && !Str::isMatch([], 'abc')
        && Str::startsWith('abc', ['b', 'a'])
        && Str::startsWith('abc', new ArrayIterator(['a']))
        && Str::startsWith('abc', 'a')
        && !Str::startsWith('abc', []);
} finally {
    restore_error_handler();
}

return $held && $read === [];
