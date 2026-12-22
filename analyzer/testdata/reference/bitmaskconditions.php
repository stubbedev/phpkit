<?php
namespace Bitmaskconditions;
use function PHPStan\dumpType;
function a(int $f, bool $c): void {
  $x = false;
  if ($f & 2) { $x = true; }
  if ($x) { dumpType($f & 2); }
}
function b(int $f, bool $c): void {
  $x = false;
  if ($c && $f & 2) { $x = true; }
  if ($x) { dumpType($f & 2); }
}
function c(array $f, bool $c): void {
  $x = false;
  if ($c && $f['a']) { $x = true; }
  if ($x) { dumpType($f['a']); }
}
function d(?int $f, bool $c): void {
  $x = false;
  if ($c && $f) { $x = true; }
  if ($x) { dumpType($f); }
}
/** @param int<1,2> $r */
function e(int $r, int $f, bool $c): void {
  if ($r) { echo 1; }
  if ($r && $c) { echo 1; }
  if ($f & 2) { $z = $f & 2; if ($z) { echo 1; } }
}
