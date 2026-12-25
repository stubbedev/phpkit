<?php

namespace PartlyArrayOperands;

/** @param list<int>|int $u */
function sums(array|int $u): void
{
    $a = $u + 1;
    strlen($a);
    $b = 1 + $u;
    strlen($b);
    $c = $u - 1;
    strlen($c);
    $d = $u * 2;
    strlen($d);
    $e = $u % 2;
    strlen($e);
    $f = $u / 2;
    strlen($f);
    $u += 1;
    strlen($u);
}

/** @param list<int>|string $text
 * @param list<int>|null $none
 * @param list<int>|float $real
 * @param list<int> $all */
function others(array|string $text, ?array $none, array|float $real, array $all, int $i): void
{
    $a = $text + 1;
    \count($a);
    $b = $none + 1;
    \count($b);
    $c = $real + 1.5;
    \count($c);
    $d = $all + 1;
    strlen($d);
    $e = $real + $all;
    strlen($e);
    $g = $all - $i;
    strlen($g);
}
