<?php
namespace Mixedcomparisons;
use function PHPStan\dumpType;
function b(mixed $m, mixed $n, mixed $o, mixed $p, mixed $q, mixed $r, mixed $s, string|int $t, array|string $u, mixed $v, mixed $w): void {
  if (!class_exists($m)) { dumpType($m); }
  if (!is_callable($n)) { dumpType($n); }
  if (!is_numeric($o)) { dumpType($o); }
  if (!is_a($p, 'A', true)) { dumpType($p); }
  if (!is_iterable($q)) { dumpType($q); }
  if (!is_countable($r)) { dumpType($r); }
  if (!is_object($s)) { dumpType($s); }
  if (!class_exists($t)) { dumpType($t); }
  if (!is_callable($u)) { dumpType($u); }
  if (!is_scalar($v)) { dumpType($v); }
  if (!enum_exists($w)) { dumpType($w); }
}
