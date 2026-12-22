<?php
namespace Capturewrites;
use function PHPStan\dumpType;
/** @param array{a: int} $a */
function viaClosureRef(array $a, bool $b): void {
  $k = 'x'; $f = function () use (&$k): void { $k = 'a'; }; dumpType($k); $f(); dumpType($k);
  $m = 1; $g = function () use (&$m): void { dumpType($m); $m = 'b'; dumpType($m); }; dumpType($m); if ($b) { $g(); } dumpType($m);
  $n = null; array_map(function (int $x) use (&$n): void { $n = $x; }, [1]); dumpType($n);
  $items = []; $add = function (string $s) use (&$items): void { $items[] = $s; }; $add('a'); $add('b'); dumpType($items);
  $o = null; $run = fn (callable $c) => $c(); $run(function () use (&$o) { $o = 5; }); dumpType($o);
}
