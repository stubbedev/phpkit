<?php

namespace App\ConditionalBuiltins;

final class B
{
    /** @param list<int> $xs */
    public static function mapped(array $xs): int
    {
        return count(array_map(fn (int $a): int => $a + 1, $xs));
    }

    /** @param list<int> $xs */
    public static function mappedImpure(array $xs): int
    {
        return count(array_map(fn (int $a): int => print $a, $xs));
    }

    /** @param list<int> $xs */
    public static function filtered(array $xs): int
    {
        return count(array_filter($xs, fn (int $a): bool => $a > 1));
    }

    /** @param list<int> $xs */
    public static function filteredPlain(array $xs): int
    {
        return count(array_filter($xs));
    }
}

/** @param list<int> $xs */
function run(array $xs): void
{
    B::mapped($xs);
    B::mappedImpure($xs);
    B::filtered($xs);
    B::filteredPlain($xs);
    array_map(fn (int $a): int => $a, $xs);
    array_map(fn (int $a): int => print $a, $xs);
    array_filter($xs, fn (int $a): bool => $a > 1);
    array_filter($xs);
    call_user_func('strlen', 'x');
}

/**
 * @param list<int> $xs
 * @return list<int>
 * @phpstan-pure
 */
function pureMap(array $xs): array
{
    return array_map(fn (int $a): int => print $a, $xs);
}
