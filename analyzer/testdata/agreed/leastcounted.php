<?php

namespace Agreed\LeastCounted;

function matched(string $s): void
{
    preg_match('/a(b)?(c)?/', $s, $m);
    if (count($m) > 2) {
        \Agreed\shown($m);
    }
    if (2 <= \count($m)) {
        \Agreed\shown($m);
    }
    if (1 < count($m)) {
        \Agreed\shown($m);
    }
    if (count($m) < 2) {
        return;
    }
    \Agreed\shown($m);
}

/**
 * @param array{a: int, b?: int} $s
 * @param array{a: int, b?: int, c?: int} $t
 */
function shaped(array $s, array $t): void
{
    if (count($s) > 1) {
        \Agreed\shown($s);
    }
    if (count($t) > 1) {
        \Agreed\shown($t);
    }
    if (count($t) > 2) {
        \Agreed\shown($t);
    }
}

/** @param array{a: list<int>, b?: int} $s */
function within(array $s): void
{
    if (count($s, COUNT_RECURSIVE) > 1) {
        \Agreed\shown($s);
    }
}
