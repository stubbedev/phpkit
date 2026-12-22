<?php
namespace Guardedpaths;
use function PHPStan\dumpType;
class E { /** @var array<int> */ public array $levels = []; function set(callable $h): void {} static function cb(): ?callable { return null; } }
class O { public ?int $n = null; }
function a(?callable $handler, callable $h): void {
  if (!\is_array($handler) || !$handler[0] instanceof E) { return; }
  dumpType($handler); dumpType($handler[0]);
  if ($handler !== $h) { dumpType($handler[0]); $handler[0]->set($h); }
  dumpType($handler[0]);
}
function a2(?callable $handler, callable $h): void {
  if (!\is_array($handler) || !$handler[0] instanceof E) { return; }
  if (!$handler) { return; }
  dumpType($handler[0]);
  $handler = $handler[0]; dumpType($handler);
}
function a3(callable $h): void {
  $handler = null; $n = 10;
  while (!\is_array($handler) || !$handler[0] instanceof E) { $handler = E::cb(); if (!$handler) { break; } if (0 === --$n) { $handler = null; break; } }
  dumpType($handler);
  if (!$handler) { return; }
  dumpType($handler); dumpType($handler[0]);
}
function b(object $o, O|string $os, ?object $on): void {
  if (isset($o->b)) { echo $o->b; }
  if (isset($os->n)) { echo $os->n; }
  if (isset($on->n)) { echo $on->n; }
  if (!empty($o->c)) { echo $o->c; }
  echo $o->q ?? 1;
}
/** @param array<mixed> $am
 * @param list<int> $l */
function c(array $am, array $l, mixed $m): void {
  var_dump(array_map(fn ($a7, $a8) => [$a7, $a8], $am, $am)); var_dump(array_map(fn (int $a7, int $a8) => $a7 + $a8, $l, $l));
  var_dump(array_map(fn ($a7, $a8, $a9) => 1, $l, $l)); var_dump(array_map(fn ($a7, $a8) => 1, $l)); var_dump(array_map(fn ($a, $b) => 1, $m, $m));
}
/** @template T */ interface PI { }
/** @template T
 * @param PI<T> $x
 * @return T */
function d1($x) { throw new \Exception; }
function d(PI $p, mixed $m): void { d1($p); dumpType(d1($p)); d1($m); }
