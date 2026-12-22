<?php
namespace Itemcallbacks;
/** @param array<mixed> $am */
function c(array $am, array $raw, mixed $m): void {
  var_dump(array_map(fn (int $a7) => 1, $am));
  var_dump(array_map(fn (int $a7) => 1, $raw));
  var_dump(array_map(fn (int $a7) => 1, $m));
  var_dump(array_map(fn (int $a7, int $b) => 1, $am, $am));
  var_dump(array_map(fn (int $a7, int $b) => 1, $raw, $raw));
  var_dump(array_filter($am, fn (int $a7) => true));
  var_dump(array_filter($raw, fn (int $a7) => true));
  var_dump(array_find($am, fn (int $a7) => true));
  var_dump(array_find($raw, fn (int $a7) => true));
  array_walk($am, function (int $a7) {});
  array_walk($raw, function (int $a7) {});
  var_dump(array_filter($am, fn (mixed $a7, int $k) => true, ARRAY_FILTER_USE_BOTH));
  var_dump(array_map('strtoupper', $am));
  var_dump(array_map('strtoupper', $raw));
  var_dump(array_map(strtoupper(...), $am));
}
/** @param list<int> $l
 * @param array<string, string> $s */
function d(array $l, array $s, int $mode, mixed $m): void {
  var_dump(array_map(fn ($a, $b) => \PHPStan\dumpType($a, $b), $l, $s));
  var_dump(array_map(fn ($a, $b) => \PHPStan\dumpType($a, $b), [1], ['a', 'b']));
  var_dump(array_map(fn ($a, $b) => \PHPStan\dumpType($a, $b), ...[[1], ['a']]));
  var_dump(array_filter($l, fn (int $a, int $k) => true, $mode));
  var_dump(array_filter($l, fn (int $a, int $k) => true, ARRAY_FILTER_USE_BOTH));
  var_dump(array_filter($s, fn (int $k) => true, ARRAY_FILTER_USE_KEY));
  var_dump(array_filter($s, fn (int $k) => true, $mode));
  var_dump(array_filter($s, fn (string $k) => 1));
  var_dump(array_filter($s, 'strlen'));
  var_dump(array_any($s, fn (string $k, int $x) => true));
  var_dump(array_all($s, fn (int $k, string $x) => true));
  var_dump(array_find_key($s, fn (int $k, string $x) => true));
  array_walk($s, function (string &$v, string $k, int $e) {}, 1);
  array_walk($s, function (string &$v, string $k, int $e) {});
  array_walk($m, function (string &$v, string $k) {});
  var_dump(array_map(callback: fn (int $k) => true, array: $s));
  var_dump(array_filter(callback: fn (int $k) => true, array: $s));
}
