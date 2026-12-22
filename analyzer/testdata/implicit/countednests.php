<?php
namespace Countednests;
function c(array $x, int $l, int $n): void {
    $u = [];
    for ($k = 0; $k < $n; ++$k) {
        if (!\array_key_exists($k, $u) || !\array_key_exists($l, $u[$k])) { $u[$k][$l] = $x; }
        $u[$k][$l]['c'] = 1;
    }
}
