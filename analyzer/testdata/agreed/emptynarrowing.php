<?php
namespace Agreed\Emptynarrowing;
/** @param array<string, int> $a
 * @param list<int> $l */
function t1(array $a, array $l, string $s, ?int $i, mixed $m, bool $b, ?\ArrayObject $o, int $n, float $f): void {
  if (empty($a)) { \Agreed\shown($a); } else { \Agreed\shown($a); }
  if (empty($l)) { \Agreed\shown($l); }
  if (empty($s)) { \Agreed\shown($s); }
  if (empty($i)) { \Agreed\shown($i); }
  if (empty($m)) { \Agreed\shown($m); }
  if (empty($b)) { \Agreed\shown($b); }
  if (empty($o)) { \Agreed\shown($o); }
  if (empty($n)) { \Agreed\shown($n); }
  if (empty($f)) { \Agreed\shown($f); }
  if (rand()) { $z = 1; }
  if (empty($z)) { echo $z; }
  if (empty($z)) { \Agreed\shown($z ?? 'u'); }
}
