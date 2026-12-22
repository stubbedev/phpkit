<?php
namespace Arraykeysof;
use function PHPStan\dumpType;
/** @param array<string, int> $s
 * @param array<int> $k */
function f(array $s, array $k, mixed $m, $n, array $r): void {
  dumpType(array_keys($m)); dumpType(array_keys($n)); dumpType(array_keys($r)); dumpType(array_keys($k));
  dumpType(array_keys($s, 1)); dumpType(array_keys($k, 1)); dumpType(array_keys($m, 1)); dumpType(array_keys($s, 1, true));
  array_map(fn (int $x) => 1, array_keys($m)); 
  array_map(fn (int $x) => 1, array_keys($n)); 
  array_map(fn (int $x) => 1, array_keys($r)); 
  array_map(fn (int $x) => 1, array_keys($k, 1)); 
}
