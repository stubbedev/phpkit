<?php
namespace Agreed\Takenitems;
function f(bool $b, int $n): void {
    $a = $b ? ['x'] : ['H', 'M'];
    \Agreed\shown(array_pop($a));
    \Agreed\shown($a);
    $k = ['a' => 1, 5 => 'z', 'b' => 2.5];
    \Agreed\shown(array_shift($k));
    \Agreed\shown($k);
    \Agreed\shown(array_pop($k));
    \Agreed\shown($k);
    \Agreed\shown(array_shift($k));
    \Agreed\shown($k);
    \Agreed\shown(array_shift($k));
    \Agreed\shown($k);
    $o = ['a' => 1];
    if ($b) { $o['c'] = 'x'; }
    \Agreed\shown(array_pop($o));
    \Agreed\shown($o);
    $l = [1, 'two', 3.0];
    while (($i = array_shift($l)) !== null) {
        \Agreed\shown($i);
        if ($n > 3) { $l[] = true; }
    }
    \Agreed\shown($l);
    $e = $b ? [] : ['q'];
    \Agreed\shown(array_pop($e));
    \Agreed\shown($e);
    $m = ['p', 'q'];
    array_pop($m);
    $m[] = 'r';
    \Agreed\shown($m);
    \Agreed\shown(end($m));
    \Agreed\shown(reset($m));
}
