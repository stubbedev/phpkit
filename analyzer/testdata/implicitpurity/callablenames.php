<?php

namespace App\CallableNames;

/** @phpstan-pure */
function pure(string $s): int
{
    return strlen($s);
}

function implicit(string $s): int
{
    return strlen($s);
}

final class K
{
    /** @phpstan-pure */
    public static function measured(string $s): int
    {
        return strlen($s);
    }
}

/** @param list<string> $xs */
function run(array $xs): void
{
    call_user_func('App\CallableNames\pure', 'x');
    call_user_func('\App\CallableNames\pure', 'x');
    call_user_func('App\CallableNames\implicit', 'x');
    call_user_func('App\CallableNames\K::measured', 'x');
    call_user_func(['App\CallableNames\K', 'measured'], 'x');
    call_user_func('var_dump', 'x');
    array_map('strlen', $xs);
    array_map('App\CallableNames\pure', $xs);
    array_map('App\CallableNames\implicit', $xs);
}
