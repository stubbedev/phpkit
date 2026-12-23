<?php

namespace ManyFacts;

function either(?int $a, ?int $b, ?int $c, ?int $d, ?int $e, ?int $f, ?int $g, ?int $h): int
{
    if ($a === null || $b === null || $c === null || $d === null || $e === null || $f === null || $g === null || $h === null) {
        return 0;
    }

    return $a + $h;
}

/** @param array<string, int> $o */
function flagged(array $o): int
{
    $a = isset($o['a']) ? $o['a'] : null;
    $b = isset($o['b']) ? $o['b'] : null;
    $c = isset($o['c']) ? $o['c'] : null;
    $d = isset($o['d']) ? $o['d'] : null;
    if ($a !== null) {
        $p = 1;
        $q = 'q';
        $r = 1.5;
        $s = [1];
        $t = true;
        $u = 2;
        $v = 'v';
        $w = 2.5;
        $x = [2];
        $y = 3;
        $z = 'z';
        $k = 4;
    }
    if ($b !== null) {
        $l = $b;
        $m = 'm';
    }
    if ($a !== null) {
        return $p + $u + $y + $k + \strlen($q . $v . $z) + $s[0] + $x[0] + (int) ($r + $w);
    }
    if ($b !== null) {
        return $l + \strlen($m) + ($c ?? 0) + ($d ?? 0);
    }

    return $a;
}
