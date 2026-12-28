<?php

namespace App\UnknownKey;

function kept(string $key): int
{
    $kept = ['a' => 1, 'b' => 2];
    $kept[$key] = 3;

    return $kept['a'] + $kept['b'] + $kept['c'];
}

function joined(string $key): int
{
    $kept = ['a' => 1, 'b' => 2];
    $kept[$key] = 'x';

    return $kept['a'];
}

function numbered(int $key): int
{
    $kept = ['a' => 1, 5 => 2];
    $kept[$key] = 'x';

    return $kept['a'] === 1 ? $kept['a'] : 0;
}
