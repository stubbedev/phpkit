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
