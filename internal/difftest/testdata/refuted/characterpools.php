<?php

use Illuminate\Support\Str;

$pools = ['/^[a-zA-Z]+$/', '/^[0-9]+$/', '/^[^a-zA-Z0-9 ]+$/', '/^ +$/'];
$filled = 0;
foreach (range(1, 15) as $chosen) {
    $given = array_map(static fn (int $pool): bool => ($chosen >> $pool & 1) === 1, array_keys($pools));
    $password = Str::password(4, ...$given);
    $parts = array_filter($pools, static fn (string $pool): bool => array_filter(str_split($password), static fn (string $character): bool => preg_match($pool, $character) === 1) !== []);
    $filled += strlen($password) === 4 && array_keys($parts) === array_keys(array_filter($given)) ? 1 : 0;
}

return $filled === 15;
