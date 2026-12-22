<?php
namespace Mixedarithmetic;
final class Nothing {}
/** @param Nothing $type */
function show($type): void {}
/** @param array<string,int> $ar @param string|int $sn @param string|array $sa */
function f(mixed $m, bool $b, ?int $ni, string $s, array $any, array $ar, int $i, float $f, object $o, $sn, $sa): void {
show($m + $b);
show($m + $ni);
show($m + null);
show($m + $s);
show($m + "a");
show($m + "1");
show($b + $m);
show($m + $any);
show($any + $m);
show($m + $ar);
show($ar + $m);
show($m + [1]);
show([1] + $m);
show($m - $s);
show($m - $b);
show($m - $any);
show($m * $i);
show($m / $i);
show($m / $m);
show($m / 2);
show($m ** $i);
show($m | $m);
show($m | $i);
show($i | $m);
show($m | $s);
show($m & $s);
show($m & $i);
show($m & 7);
show($m ^ $m);
show($m | 1);
show($m ^ "a");
show($m | $f);
show($m | $b);
show($m << 1);
show(-$m);
show(+$m);
show(~$m);
show($m + $o);
show($m | $any);
show($m + $sn);
show($m % 0);
show($m + $m);
show($m + $sa);
show($sa + $m);
show($sn | $m);
show($m . $any);
}
