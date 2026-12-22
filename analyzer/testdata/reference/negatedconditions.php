<?php
namespace Negatedconditions;
use function PHPStan\dumpType;
/** @param list<string>|false $c
 * @param array<string, string>|null $n
 * @param array{a?: string}|false $s */
function f($c, $n, $s, int $i, string $k, bool $b): void {
  dumpType($c[1]);
  if (null !== ($c[$i] ?? null)) { dumpType($c); dumpType($c[$i + 1]); }
  if (($n[$k] ?? null) !== null) { dumpType($n); }
  if (null !== ($s['a'] ?? null)) { dumpType($s); }
  if (null !== $x = $c[0] ?? null) { dumpType($c); }
  if ($c[$i] ?? null) { dumpType($c); }
  if (isset($c[$i])) { dumpType($c); }
}
/** @param list<string>|false $c */
function g($c): void {
  for ($i = 1; null !== $x = $c[$i] ?? null; $i += 2) { dumpType($c); dumpType($c[1 + $i]); }
  dumpType($c);
  dumpType($c[3]);
}
/** @param list<string>|false $c */
function h($c): void {
  if (1 === count($c)) { return; }
  dumpType($c);
  echo $c[3];
}
/** @param list<string>|false $c */
function j($c): void {
  if (1 === strlen($c)) { return; }
  dumpType($c);
  echo $c[3];
  $c[] = 'a';
  dumpType($c);
}
