<?php

declare(strict_types=1);

namespace LambdaDocs;

/** @param callable(string): int $callback */
function take(callable $callback): int
{
    return $callback('a');
}

/** @param list<string> $texts */
function handed(array $texts): void
{
    take(/** @param int $n */ function ($n): int { return 1; });
    take(/** @param int $n */ fn($n): int => 1);
    take(/** @param int|string $n */ fn($n): int => 1);
    take(/** @param string $n */ fn($n): int => strlen($n));
    take(/** @return int */ fn($n): int => 1);
    echo count(array_map(/** @param int $n */ fn($n): int => 1, $texts));
    echo count(array_map(/** @param string $n */ fn($n): int => 1, $texts));
}

function keyed(): void
{
    $handlers = [
        /** @param int $n */
        'a' => function ($n): int { return strlen($n); },
        'b' =>
            /** @param string $n */
            fn($n): int => strlen($n),
        /** @return int */
        'c' => fn() => 'c',
    ];
    echo strlen($handlers['c']());
}

function contradicted(): void
{
    /** @param string $n */
    $param = fn(int $n): int => $n;
    echo $param(1);
    /** @return string */
    $return = function (): int { return 1; };
    echo $return();
    /** @param positive-int $n */
    $narrower = fn(int $n): int => $n;
    echo $narrower(1);
}

function unknown(): void
{
    /**
     * @param Missing $n
     * @return AlsoMissing
     */
    $f = fn($n) => $n;
    var_dump($f);
}

function generic(): void
{
    /**
     * @template T
     * @param T $value
     * @return T
     */
    $same = function ($value) {
        /** @param T $inner */
        $wrap = fn($inner) => [$inner];
        $wrap($value);

        return $value;
    };
    echo strlen($same('a')), strlen($same(1));
    /**
     * @template T of object
     * @param T $value
     * @return list<T>
     */
    $listed = fn($value) => [$value];
    echo count($listed(new \stdClass())), count($listed('a'));
}
