<?php

namespace Purecallbacks;

/**
 * @param list<int> $as
 * @phpstan-pure
 */
function f1(array $as): bool
{
    return array_all($as, static fn(int $a): bool => $a > 1);
}

/**
 * @param list<string> $as
 * @phpstan-pure
 */
function f2(array $as): bool
{
    return array_any($as, static fn(string $a): bool => preg_match('/a/', $a) === 1);
}

/**
 * @param list<int> $as
 * @return list<int>
 * @phpstan-pure
 */
function f3(array $as): array
{
    return array_values(array_filter($as, static fn(int $a): bool => $a > 1));
}

/**
 * @param list<string> $as
 * @phpstan-pure
 */
function f4(array $as): bool
{
    return array_filter($as, static fn(string $a): bool => preg_match('/a/', $a) === 1) === [];
}

/**
 * @param list<string> $as
 * @phpstan-pure
 */
function f5(array $as): ?string
{
    return array_find($as, static fn(string $a): bool => $a !== '');
}

/**
 * @param list<string> $as
 * @phpstan-pure
 */
function f6(array $as): bool
{
    return array_all($as, static function (string $a): bool { echo $a; return true; });
}
