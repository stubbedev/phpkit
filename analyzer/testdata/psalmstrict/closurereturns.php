<?php

namespace ClosureReturns;

function before(mixed $m): void
{
    $f =
        /** @return int */
        function () use ($m) { return $m; };
    strlen($f());
    $g =
        /** @return list<int> */
        function (): array { return []; };
    strlen($g());
    $h = /** @return string */ fn() => $m;
    intdiv($h(), 1);
    echo strlen($h());
}

function assigned(): void
{
    /**
     * @param int $p
     * @return int
     */
    $f = function ($p) { return $p === 1 ? 'a' : $p; };
    strlen($f(1));
    /**
     * @return array
     * @psalm-return list<int>
     */
    $g = fn(): array => [];
    strlen($g());
}

/** @return list<int> */
function passed(): array
{
    return array_map(
        /** @return string */
        function (string $s) { return $s; },
        ['a'],
    );
}

/** @return \Closure(): int */
function handed(): \Closure
{
    return
        /** @return string */
        function () { return 'a'; };
}

function nested(): void
{
    $f =
        /** @return int */
        function () {
            $inner = /** @return string */ fn() => 'a';
            return $inner();
        };
    strlen($f());
    $g =
        /** @return \Generator<int, string> */
        function () { yield 1 => 'a'; };
    strlen($g());
    $h = /** @return void */ function () { echo 1; };
    $h();
    $native = function (): int { return 1; };
    strlen($native());
}
