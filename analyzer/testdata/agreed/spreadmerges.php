<?php
namespace Agreed\Spreadmerges;
class A {
 /** @param non-empty-list<non-empty-list<int>> $l
  * @param non-empty-list<non-empty-array<string,int>> $m
  * @param list<non-empty-list<int>> $n
  * @param array<string, non-empty-list<int>> $o
  * @param non-empty-array<string, non-empty-list<int>> $p */
 function a(array $l, array $m, array $n, array $o, array $p): void { \Agreed\shown(array_merge(...$l)); \Agreed\shown(array_merge(...$m)); \Agreed\shown(array_merge(...$n)); \Agreed\shown(array_merge(...array_values($o))); \Agreed\shown(array_merge(...array_values($p))); \Agreed\shown(array_merge([], ...$n)); \Agreed\shown(array_merge([1], ...$n)); }
 /** @param non-empty-list<list<int>> $l */ function a2(array $l): void { \Agreed\shown(array_merge(...$l)); }
 /** @param non-empty-array<int|string, int> $n */
 function c(array $n): void { \Agreed\shown(array_keys($n)); $a = array_fill(0, count($n), 'x'); \Agreed\shown($a); \Agreed\shown(array_fill(0, count($n) - 1, 1)); }
}
