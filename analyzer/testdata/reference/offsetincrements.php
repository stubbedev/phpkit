<?php
namespace Offsetincrements;
use function PHPStan\dumpType;
/** @param array{0: string, 1: int}|list<array{0: string, 1?: int}> $p
 *  @param array<int, string>|array<int, int> $q
 *  @param list<int>|list<string>|int $r */
function a($p, $q, $r): void {
  if (is_string($p[0])) { dumpType($p); } else { dumpType($p); }
  if (is_string($q[0])) { dumpType($q); } else { dumpType($q); }
  if (isset($q[0]) && is_string($q[0])) { dumpType($q); }
  if (is_array($r) && is_string($r[0])) { dumpType($r); }
  if ($q[1] === 'a') { dumpType($q); }
  if ($q[1]) { dumpType($q); }
  foreach ($q as $v) { if (is_string($v)) { dumpType($q); } }
}
