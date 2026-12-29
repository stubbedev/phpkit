<?php

namespace SettledKeys;

/** @param array<string, string> $t */
function known(array $t): void
{
    $k = array_key_first($t);
    if (is_string($k)) {
        var_dump(is_int($k));
    }
    $joined = 'a' . $k;
    var_dump(is_int($joined));
    $cast = (string) $k;
    var_dump(is_int($cast));
    foreach ($t as $value) {
        var_dump(is_int($value));
    }
    foreach (['a' => 1, 'b' => 2] as $name => $value) {
        var_dump(is_int($name));
    }
}

/** @param array<string, string> $t */
function testedTwice(array $t): void
{
    foreach ($t as $key => $value) {
        if (is_int($key)) {
            continue;
        }
        var_dump(is_string($key), is_int($key), $value);
    }
}

/** @param array<string, string> $t */
function values(array $t): void
{
    array_walk($t, function ($value, $key): void {
        var_dump(is_int($value));
    });
    var_dump(array_filter($t, fn($value) => is_int($value)));
    var_dump(array_filter($t, fn($value, $key) => is_int($value), ARRAY_FILTER_USE_BOTH));
    var_dump(array_map(fn($value) => is_int($value), $t));
    usort($t, fn($x, $y) => is_int($x) ? 1 : 0);
}
