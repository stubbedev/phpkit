<?php
namespace Callablearity;
/** @param callable(int, int): mixed $a
 * @param callable(int): mixed $b
 * @param \Closure(int, int): mixed $c
 * @return callable(int): mixed */
function f($a, $b, $c, bool $x) {
  if ($x) { return $x ? $a : $b; }
  return $x ? $a : static function (int $i): void { echo $i; };
}
/** @param array{a?: callable(int, int): mixed, c?: callable(int, int): mixed, b?: string, ...} $x
 * @return array{a?: callable(int): mixed, c?: callable(int): mixed, b?: string, ...} */
function g($x) {
  if (is_callable($x['a'] ?? null)) { $z = $x['a']; $x['a'] = static function (int $i) use ($z): void { $z($i, 1); }; }
  if (is_callable($x['c'] ?? null)) { $z = $x['c']; $x['c'] = static function (int $i) use ($z): void { $z($i, 1); }; }
  return $x;
}
