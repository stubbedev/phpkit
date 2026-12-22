<?php
namespace UnresolvableTemplates;
/**
 * @template T
 */
class Box {
  /**
   * @param T $v
   */
  function __construct(public $v) {}
}
/**
 * @template K of array-key = array-key
 * @template V
 * @param array<K, V>|V|null $a
 * @return ($a is null ? array{} : ($a is array ? array<K, V> : array{V}))
 */
function wrap($a) { return (array) $a; }
/**
 * @template T
 * @param T $a
 * @return T
 */
function id($a) { return $a; }
/**
 * @template T
 * @param T|null $a
 * @return Box<T>
 */
function opt($a) { return new Box($a); }
/**
 * @template T
 * @param T $a
 * @param callable(T): bool $f
 * @return void
 */
function two($a, callable $f) {}
/**
 * @return never
 */
function nev() { exit; }
/**
 * @param int $i
 * @param Box<never> $n
 */
function run(int $i, string $s, $n) {
  if (is_int($i)) {} else { wrap($i); }
  if (!is_int($i)) { id($i); }
  if (!is_int($i)) { opt($i); }
  if (!is_int($i)) { two($i, fn ($x) => true); }
  if (!is_int($i)) { new Box($i); }
  if (!is_int($i)) { id([$i]); }
  if (!is_int($i)) { strlen($i); }
  foreach ([] as $x) { wrap($x); id($x); }
  $e = [];
  foreach ($e as $x) { wrap($x); id($x); }
  id($n->v);
  $q = $n->v;
  id($q);
  wrap($q);
  id(nev());
}
function run2(int $i, string $s) {
  if (!is_int($i)) { $j = $i; id($j); }
  if (is_int($s)) { id($s); wrap($s); }
  $m = match(true) { is_int($i) => 1, default => id($i) };
}
/**
 * @param int[] $l
 */
function run3(array $l, int $i, $m, int|string $u) {
  foreach ([] as $k => $x) { id($k); two($x, fn ($q) => $q); }
  foreach (array_filter([], 'strlen') as $x) { id($x); }
  switch ($u) { case is_int($u): break; default: id($u); }
  $r = is_int($i) || id($i);
  $c = fn (int $z) => is_int($z) ? 1 : id($z);
  $r = is_int($u) ? 1 : (is_string($u) ? 2 : id($u));
  $r = is_int($u) ? 1 : (is_string($u) ? 2 : new Box($u));
  $r = is_int($u) ? 1 : (is_string($u) ? 2 : opt($u));
}
