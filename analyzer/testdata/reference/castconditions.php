<?php
namespace Castconditions;
use function PHPStan\dumpType;
function a(?string $s, mixed $m, bool $b, ?int $i, ?array $n): void {
  $k = (bool) $s; if ($k) { dumpType($s); } else { dumpType($s); }
  if ((bool) $i) { dumpType($i); } else { dumpType($i); }
  if (!(bool) $n) { dumpType($n); } else { dumpType($n); }
  if (true === (bool) $m['x']) { dumpType($m['x']); } echo $m['x'];
  $q = (bool) $m['c']; if (!$q) { return; } dumpType($m['c']);
  $z = !$m['d']; if (!$z) { return; } dumpType($m['d']);
  $y = $m['e'] === 5; if (!$y) { return; } dumpType($m['e']);
  if ((bool) $m['f']) { echo 1; } echo $m['f'];
}
