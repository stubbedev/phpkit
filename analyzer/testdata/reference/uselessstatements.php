<?php
namespace Uselessstatements;
use function PHPStan\dumpType;
function s(): string { return 'a'; }
function s2(): string { return 'a'; }
/** @return array<int> */ function ar(): array { return []; }
class P { public string $p = ''; public ?P $q = null; function m(): string { return ''; } }
function a(string $v, P $o): void {
  if (is_string($a = s())) { echo 1; }
  if (!is_string($b = s())) { echo 1; }
  if (is_string($c = $v)) { echo 1; }
  if (is_string($o->p = s())) { echo 1; }
  if (is_string($d = $e = s())) { echo 1; }
  $x = is_string($f = s());
  if (is_int($g = s())) { echo 1; }
  if (!is_int($h = s2())) { echo 1; }
  if (is_string($o->p)) { echo 1; }
  if (is_string($o->m())) { echo 1; }
  if (is_string($i = $o->m()) && $i) { echo 1; }
  if ($v && is_string($i = $o->m())) { echo 1; }
  if (is_string($i .= 'a')) { echo 1; }
  if (is_string([$j] = [1])) { echo 1; }
  if (is_array($k = ar()) && $k !== []) { echo 1; }
  while (is_string($l = s())) { echo 1; }
  echo is_string($n = s()) ? 1 : 2;
  if (($q = s()) instanceof P) { echo 1; }
  if (is_string(($r = s()))) { echo 1; }
  if (is_a($z = $o, P::class)) { echo 1; }
}
