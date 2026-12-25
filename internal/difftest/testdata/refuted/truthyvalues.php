<?php

use Symfony\Component\String\UnicodeString;

$file = tempnam(sys_get_temp_dir(), 'hash');
$hash = hash_file('xxh128', $file);
unlink($file);
$parse = new ReflectionMethod(UnicodeString::class, 'parseTrimChars');
foreach (['a', '..', '0..9', "\u{e9}..\u{ff}"] as $chars) {
    $ranges = $parse->invoke(null, $chars)[2];
    if ($ranges !== null && !str_starts_with($ranges, '{^[')) {
        return false;
    }
}

return strlen($hash) === 32 && $parse->isPrivate() && (new UnicodeString('00a0'))->trim('0..9')->toString() === 'a';
