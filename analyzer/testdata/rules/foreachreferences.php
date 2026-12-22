<?php
namespace Rules\ForeachReferences;
function a(array $rows, bool $b): void {
  while (rand()) { foreach ($rows as &$x) { } }
}
function b(array $rows, bool $b): void {
  while (rand()) { foreach ($rows as &$x) { } unset($x); }
}
function c(array $rows, bool $b): void {
  foreach ($rows as &$x) { }
  if ($b) { unset($x); }
  $x = 1;
}
function d(array $rows, bool $b): void {
  foreach ($rows as &$x) { }
  if ($b) { unset($x); } else { return; }
  $x = 1;
}
function e(array $rows, bool $b): void {
  foreach ($rows as &$x) { $x = 1; }
  if ($b) { $x = 1; }
  $x = 1;
  $x['a']['b'] = 1;
  foreach ($rows as $x => $y) {}
  foreach ($rows as $k => [$x, $z]) {}
  [$x, [$x]] = [1, [2]];
  try {} catch (\Exception $x) {}
  global $x;
  static $x;
}
function f(array $rows): void {
  foreach ($rows as $k => &$x['a']) { }
  $x['a'] = 1;
  $x = 1;
}
function g(array $rows): void {
  foreach ($rows as [&$x, &$y]) { }
  $x = 1;
}
function h(array $rows): void {
  foreach ($rows as &$x) { foreach ($x as &$y) { $y = 1; } }
  $y = 1;
  $f = function () { $y = 1; };
  $g = function () use ($y) { $y = 1; };
  $h = fn () => $y = 2;
}
final class P { /** @var array<int, int> */ public array $i = []; public int $p = 1; public static int $s = 1;
 public function a(): void { foreach ($this->i as &$this->p) {} $this->p = 2; foreach ($this->i as &self::$s) {} self::$s = 2; foreach ($this->i as &$x) {} $this->b(); $x = 1; $x = 1; }
 public function b(): void { foreach ($this->i as &$x) { if ($x) { break; } } $x = 1; }
 public function c(): void { foreach ($this->i as &$x) { if ($x) { return; } } $x = 1; }
 public function d(): void { foreach ($this->i as &$x) { continue; } $x++; --$x; $x **= 2; $x ??= 1; preg_match('/a/', 'b', $x); }
 public function e(): void { $x = 5; foreach ($this->i as $k => $x) {} $x = 1; foreach ($this->i as &$x) {} echo $x; $y = $x; $z = &$x; $z = 1; }
}
foreach ([1] as &$top) {}
$top = 1;
