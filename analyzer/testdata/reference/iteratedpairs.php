<?php
namespace Iteratedpairs;
use function PHPStan\dumpType;
/** @template T
 * @param list<int> $l
 * @param list<T> $t
 * @param array<string, int> $m
 * @param non-empty-list<int> $n */
function f(array $l, array $t, array $m, array $n, bool $b): void {
  $x = $b ? [] : $n; dumpType($x);
  if ($l) { dumpType($l); } else { dumpType($l); } dumpType($l);
  if ($t) { echo 1; } dumpType($t);
  if ($m !== []) { echo 1; } dumpType($m);
  foreach ($t as $v) { echo 1; } dumpType($t);
  if (count($t) === 0) { echo 1; } dumpType($t);
}
