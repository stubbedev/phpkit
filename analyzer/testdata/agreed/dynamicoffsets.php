<?php
namespace Agreed\Dynamicoffsets;
class A { 
 function q(string $x): string { return $x; }
 /** @param string|array<string> $v */ function quote($v): string { if (is_array($v)) { \Agreed\shown([$this, __FUNCTION__]); \Agreed\shown([$this, 'q']); return implode(',', array_map([$this, __FUNCTION__], $v)); } return $v; }
 /** @param int|string|array<string> $v */ function quote3($v): string { if (is_array($v)) { return implode(',', array_map([$this, __FUNCTION__], $v)); } return 'a'; }
 function run2(): void { if (!method_exists($this, 'run')) { throw new \Exception; } $cb = fn () => $this->call([$this, 'run']); $this->call([$this, 'run']); $x = [$this, 'run'];  $this->call($x); }
 function run3(A $b): void { if (method_exists($b, 'run')) { $this->call([$b, 'run']); $this->call([$this, 'run']); } $this->call([$b, 'run']);}
 function call(callable|string $c): void {}
}
/** @param array<string|\Stringable|false> $env */
function e1(array $env, string $k): void { if (false === $env[$k]) { return; } \Agreed\shown($env[$k]); }
/** @param array<string|\Stringable|false> $env */
function e2(array $env, string $k): void { if (!isset($env[$k]) || false === $env[$k]) { return; } \Agreed\shown($env[$k]); }
/** @param array<string|\Stringable|false> $env
 * @param array{string, non-empty-string} $m */
function e3(array $env, array $m): void { if (!isset($env[$m[1]]) || false === $env[$m[1]]) { return; } \Agreed\shown($env[$m[1]]); }
/** @param array<string|\Stringable|false> $env
 * @param array{string, non-empty-string} $m */
function e4(array $env, array $m): void { if (false === $env[$m[1]]) { return; } \Agreed\shown($env[$m[1]]); }
function k1(int|string $k, mixed $v): void { if (is_string($k) && is_string($v)) { return; } \Agreed\shown($k); if (is_array($v)) { return; } \Agreed\shown($k); if (is_null($v)) { \Agreed\shown($k); } }
/** @param array-key $k */ function k2($k, mixed $v): void { if (is_string($k) && is_string($v)) { return; }  if (is_array($v)) { return; }  if (is_null($v)) {  } }
/** @param array<mixed> $a */ function k3(array $a, mixed $v): void { $k = key($a); foreach ($a as $k => $_) { if (is_string($k) && is_string($v)) { return; }  if (is_string($k)) {  } else {  }  } }
function p1(string $p, int $l): void {   }
/** @param list<string> $a
 * @param non-empty-list<string> $b
 * @param array<int, string> $c
 * @param non-empty-array<int, string> $d */ function p2(array $a, array $b, array $c, array $d): void {  [$x, $y] = $b + [1, 2];  $z = $b + [0 => 1, 1 => null];  }
function o1(?string $c, string $n, int|null $i, bool|null $b, ?array $a, string|int|null $m): void { if ($c == '') { \Agreed\shown($c); } else { \Agreed\shown($c); } if ($n == '') { \Agreed\shown($n); } else { \Agreed\shown($n); } if ($i == 0) { \Agreed\shown($i); } else { \Agreed\shown($i); } if ($i == '') { \Agreed\shown($i); } else { \Agreed\shown($i); } if ($b == '') { \Agreed\shown($b); } else { \Agreed\shown($b); } if ($m == '') { \Agreed\shown($m); } else { \Agreed\shown($m); } }
function o2(?string $c, string $n, int|null $i, ?array $a, string|int|null $m, mixed $x, ?\stdClass $o): void { if ($c == null) {  } else {  } if ($a == []) {  } else {  } if ($c == 'a') {  } else {  } if ($x == '') {  } else {  } if ($i == 1) {  } else {  } if ($c == '0') {  } else {  } if ($n == 0) {  } else {  } }
