<?php
namespace Foundoffsets;
use function PHPStan\dumpType;
/** @param array{a?: int|null, b?: string, ...} $c
 * @param array<string, int|null> $m
 * @param array{x: int, y: string} $s */
function f(array $c, array $m, string $k, array $s, bool $b): void {
  foreach (['x', 'a'] as $h) { if (array_key_exists($h, $c)) { dumpType($c[$h]); } }
  if (array_key_exists($k, $m)) { dumpType($m[$k]); if ($m[$k] !== null) { dumpType($m[$k]); } }
  if (array_key_exists($k, $s)) { dumpType($s[$k]); dumpType($k); }
  if ($m['q'] ?? false) { dumpType($m['q']); }
  if ($b) { $z = 1; }
  if ($z ?? null) { dumpType($z); }
}
