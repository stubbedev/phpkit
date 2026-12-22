<?php
namespace Bitmaskmemory;
use function PHPStan\dumpType;
function a(int $f, bool $c): void {
  if ($f & 2) { dumpType($f & 2); if ($f & 2) { echo 1; } }
  $x = false;
  if ($c && $f & 2) { $x = true; dumpType($f & 2); }
  if ($x) { dumpType($f & 2); }
  if ($x && $f & 2) { echo 1; }
  if ($c || $x && $f & 2) { echo 1; }
  $f = 7;
  if ($x) { dumpType($f & 2); }
}
function b(int $f, bool $c, string $u): void {
  $x = false;
  if (22 === strlen($u) && $f & 2) { $u = 'aaa' . $u; $x = true; }
  if (16 === strlen($u) && $f & 1 || $x && $f & 2) { echo 1; }
}
function c(int $f): void {
  if (!($f & 2)) { dumpType($f & 2); return; }
  dumpType($f & 2); dumpType($f & 4);
  while ($f & 4) { $f = $f - 1; dumpType($f & 4); }
  dumpType($f & 4);
}
function d(int $f): void {
  if (($f & 2) === 2) { dumpType($f & 2); }
  if (0 !== ($f & 2)) { dumpType($f & 2); }
  if (($f & 2) > 0) { dumpType($f & 2); }
  $g = $f & 6; if ($g) { dumpType($g); dumpType($f & 6); }
}
