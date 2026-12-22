<?php
namespace Handlerlists;
use function PHPStan\dumpType;
class E { static function cb(): ?callable { return null; } static function n(): ?int { return 1; } }
function a(): void { $x = null; $hs = [];
  while ($x === null) { $x = E::n(); if ($x === null) { break; } $hs[] = $x; }
  dumpType($hs); dumpType($x);
  if ($x === null) { return; }
  dumpType($hs);
  foreach ($hs as $h) { echo 1; }
  echo $h;
}
function b(): void { $x = null; $hs = [];
  while ($x === null) { $x = E::n(); if ($x === null) { break; } $hs[] = $x; }
  foreach ($hs as $h) { echo 1; }
  if ($x === null) { return; }
  dumpType($hs);
  echo $h;
}
/** @param list<int> $l */
function c(array $l, bool $b): void {
  foreach ($l as $k) { echo 1; }
  if ($l) { echo $k; }
  if ($l !== []) { echo $k; }
  if (count($l) > 0) { echo $k; }
  if (!$l) { return; }
  echo $k;
}
function d(bool $b, bool $c): void {
  if ($b) { $x = 1; } if ($x ?? null) { echo $x; }
  if ($c) { $m = 1; $y = 'a'; } else { $m = 0; }
  if ($m) { $z = 'b'; }
  if ($c) { echo $z; echo $y; }
}
function e(): void { $p = null; $hs = []; $n = 10; $x = null;
  while ($x === null) { $x = E::n(); if (!$x) { break; }
    if ($x !== $p) { $hs[] = $x; $p = $x; } elseif (0 === --$n) { $x = null; break; } }
  dumpType($hs); dumpType($x); dumpType($p);
  if (!$x) { return; }
  dumpType($hs); dumpType($p);
}
