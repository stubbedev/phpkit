<?php

namespace Features\LooseVersions;

class A {}

/**
 * @param 'a'|'b' $l
 * @param 0|1 $z
 */
function loose(string $l, int $z, string $s, int $i, array $arr, float $f): void
{
    if ($l == 0) { echo 1; }
    if ($l == $z) { echo 1; }
    if (A::class == 0) { echo 1; }
    if (A::class == 'x') { echo 1; }
    if ('abc' == 0.0) { echo 1; }
    if ('1a' == 1) { echo 1; }
    if ($arr == 0) { echo 1; }
    if ($s == $i) { echo 1; }
    if ($l == 'c') { echo 1; }
}

/**
 * @param class-string $c
 */
function classNames(string $c, bool $b): void
{
    if ($c == 0) { echo 1; }
    if ($c == '0') { echo 1; }
    if ($c == null) { echo 1; }
    if ($c == A::class) { echo 1; }
    if ($b xor true) { echo 1; }
    if ($b xor $b) { echo 1; }
}
