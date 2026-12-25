<?php
namespace Agreed\Conditionalouts;
interface I {
    /** @param-out ($s is string ? int : string) $o */
    public function two(mixed &$o, string|int $s): void;
}
/** @param-out ($s is string ? int : string) $o */
function two(mixed &$o, string|int $s): void { if (is_string($s)) { $o = 5; } else { $o = 'x'; } }
function f(I $i, mixed $m, mixed $n, mixed $k): void {
    $i->two($m, 'x');
    \Agreed\shown($m);
    $i->two($m, 4);
    \Agreed\shown($m);
    $i->two($n, 4);
    \Agreed\shown($n);
    two($k, 'x');
    \Agreed\shown($k);
    two($k, 4);
    \Agreed\shown($k);
}
