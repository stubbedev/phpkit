<?php
namespace Agreed\Loopkeys;
/** @param array<int, string> $lines */
function d(array $lines, array $x, int $l, int $n): void {
    $u = [];
    for ($k = 0; $k < $n; ++$k) {
        $u[$k][$l] = $x;
        \Agreed\shown($u);
        $u[$k][$l]['c'] = 1;
        
        \Agreed\shown($k);
    }
}
function f(int $n): void { $u = []; for ($k = 0; $k < $n; ++$k) { \Agreed\shown($u); $u[$k]['a'] = 1; \Agreed\shown($u); } }
