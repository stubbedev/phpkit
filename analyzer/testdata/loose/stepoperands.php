<?php

namespace App\StepOperands;

/** @param numeric-string $ns
 * @param array<int> $arr
 * @param non-empty-string $ne
 * @param int|array<int> $ia */
function step(int $i, float $f, string $s, string $ns, string $ne, bool $b, array $arr, ?int $n, object $o, \GMP $g, \BcMath\Number $bn, \SimpleXMLElement $x, \stdClass $c, mixed $m, $u, $ia, null $nl, int|string $is, callable $cb, iterable $it, ?bool $nb, int|bool $ib): void
{
    $t = $i; $t++;
    $t = $f; $t--;
    $t = $s; $t++;
    $t = $s; $t--;
    $t = $ns; $t--;
    $t = $ns; ++$t;
    $t = $ne; --$t;
    $t = $b; $t++;
    $t = $b; --$t;
    $t = $arr; $t++;
    $t = $arr; ++$t;
    $t = $n; $t++;
    $t = $n; $t--;
    $t = $o; $t++;
    $t = $g; $t++;
    $t = $bn; $t--;
    $t = $x; $t++;
    $t = $c; $t++;
    $t = $m; $t++;
    $t = $u; $t++;
    $t = $ia; $t++;
    $t = $nl; $t++;
    $t = $nl; $t--;
    $t = $is; $t++;
    $t = $is; $t--;
    $t = $cb; $t++;
    $t = $it; $t++;
    $t = $nb; $t++;
    $t = $ib; $t++;
    $t = 'abc'; $t--;
    $t = '12'; $t--;
    $t = 'abc'; $t++;
    $t = []; $t--;
    $t = $arr['q']; $t++;
}
