<?php
namespace Literalconditions;
use function PHPStan\dumpType;
/** @param list<string>|false $c
 * @param array<string, string>|false $n
 * @param array{a?: string, b: int}|false $s */
function f($c, $n, $s, int $i, string $k, bool $b): void {
  if ('.' !== $c[$i] || $b) { dumpType($c); }
  if ('.' !== $c[0] || $b) { dumpType($c); }
  if ('.' !== $c[$i] || '.' !== ($c[$i + 1] ?? '')) { dumpType($c); } else { dumpType($c); }
  if ('.' !== $c[$i] || 'x' !== $c[$i]) { dumpType($c); }
  if ('.' !== $c[0] || 'x' !== $c[0]) { dumpType($c); }
  if (isset($c[0]) || isset($c[0])) { dumpType($c); }
  if (isset($c[$i]) || isset($c[$i + 1])) { dumpType($c); }
  if (isset($n[$k]) || isset($n['b'])) { dumpType($n); }
  if (isset($n['a']) || isset($n['b'])) { dumpType($n); }
  if (isset($s['a']) || isset($s['b'])) { dumpType($s); }
  if ('.' !== $s['a'] || 1 !== $s['b']) { dumpType($s); }
  if ('.' === $c[$i]) { dumpType($c); } else { dumpType($c); }
  if (!('.' === $c[$i] && $b)) { dumpType($c); }
  if ($c[$i] || $c[$i + 1]) { dumpType($c); }
}
