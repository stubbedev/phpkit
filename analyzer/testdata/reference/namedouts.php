<?php

namespace NamedOuts;

use function PHPStan\dumpType;

/** @param array<string, int> $map */
function written(string $s, array $map): void
{
    preg_match(subject: $s, pattern: '/(a)(b)?/', matches: $match);
    dumpType($match);
    preg_match_all(flags: PREG_SET_ORDER, matches: $sets, subject: $s, pattern: '/(a)(b)?/');
    dumpType($sets);
    $list = [3, 1];
    sort(flags: SORT_STRING, array: $list);
    dumpType($list);
    $three = [1, 2, 3];
    array_splice(length: 1, offset: 0, array: $three);
    dumpType($three);
    array_splice(array: $three, offset: 0, replacement: ['a']);
    dumpType($three);
    $number = 1;
    settype(type: 'string', var: $number);
    dumpType($number);
    array_pop(array: $map);
    dumpType($map);
    openssl_encrypt(tag: $tag, passphrase: 'k', cipher_algo: 'aes-256-gcm', data: $s);
    dumpType($tag);
}

function matched(string $s): void
{
    if (preg_match(subject: $s, pattern: '/a(b)/', matches: $match)) {
        dumpType($match);
        dumpType($s);
    }
    preg_replace_callback(count: $count, subject: $s, pattern: '/(a)/', callback: function ($match) {
        dumpType($match);
        return '';
    });
    dumpType($count);
    array_filter(mode: ARRAY_FILTER_USE_KEY, callback: fn ($key) => dumpType($key), array: ['a' => 1]);
}

/** @param array<string, int> $map */
function skipped(string $s, array $map, mixed $value): void
{
    dumpType(json_encode($value, depth: 5));
    dumpType(json_encode($value, flags: JSON_THROW_ON_ERROR));
    dumpType(array_slice($map, 1, preserve_keys: true));
    dumpType(array_slice([1, 2, 3], 1, preserve_keys: true));
    dumpType(array_keys($map, strict: true));
    dumpType(preg_split('/a/', $s, flags: PREG_SPLIT_NO_EMPTY));
    dumpType(preg_split(flags: PREG_SPLIT_NO_EMPTY, subject: $s, pattern: '/a/'));
    dumpType(array_filter($map, mode: ARRAY_FILTER_USE_KEY));
    dumpType(round(1.55, mode: PHP_ROUND_HALF_UP));
    dumpType(filter_var($s, options: FILTER_FLAG_ALLOW_OCTAL));
    dumpType(json_decode($s, depth: 3));
}

function refused(): void
{
    array_slice(offset: 1);
    array_slice([1], 0, nope: 1);
}
