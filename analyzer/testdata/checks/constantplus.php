<?php

namespace ConstantPlusChecked;

final class Options
{
    public const COMMON = ['b' => 2, 'c' => 3];
    public const MORE = ['a' => 1] + self::COMMON;
    public const ALL = self::MORE + ['c' => 'x', 'd' => 4];
    public const LISTED = [1, 2] + [5, 6, 7];

    /** @var array<string, int> */
    public array $given = ['z' => 1] + self::COMMON;
}

const EXTRA = Options::COMMON + ['g' => 1];

function sum(): int
{
    $more = Options::MORE;
    $all = Options::ALL;
    $listed = Options::LISTED;
    $extra = EXTRA;

    return $more['a'] + $all['c'] + $all['d'] + $listed[2] + $extra['g'];
}

function missing(): int
{
    return Options::MORE['z'];
}

echo sum(), count((new Options())->given);
