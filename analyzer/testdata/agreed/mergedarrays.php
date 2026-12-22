<?php
namespace Agreed\Mergedarrays;
class M {
  /** @param list<int> $l
   * @param non-empty-list<int> $n
   * @param array<string,int> $m
   * @param array<int,int> $h
   * @param array $x
   * @param array{a?: int, b: string} $o
   * @param list<list<int>> $ll
   * @param array<string,list<int>> $ml
   * @param non-empty-array<string,int> $nm
   * @param array<int> $u */
  function a(array $l, array $n, array $m, array $h, array $x, array $o, array $ll, array $ml, array $nm, array $u): void {
    \Agreed\shown(array_merge($l, $n));
    \Agreed\shown(array_merge($l, $l));
    \Agreed\shown(array_merge($l));
    \Agreed\shown(array_merge($h, $h));
    \Agreed\shown(array_merge($h, $n));
    \Agreed\shown(array_merge($m, $n));
    
    
    
    \Agreed\shown(array_merge([1], $l));
    \Agreed\shown(array_merge($l, [1]));
    \Agreed\shown(array_merge([], $l));
    \Agreed\shown(array_merge($x, $l));
    \Agreed\shown(array_merge($o, ['a' => 2, 'c' => 5]));
    \Agreed\shown(array_merge(['a' => 2, 'c' => 5], $o));
    \Agreed\shown(array_merge([1, 2], [3]));
    \Agreed\shown(array_merge(...$ll));
    \Agreed\shown(array_merge([], ...$ll));
    \Agreed\shown(array_merge([], ...$ml));
    \Agreed\shown(array_merge([], ...array_values($ml)));
    \Agreed\shown(array_merge($u, $l));
    \Agreed\shown(array_merge($u, $u));
    \Agreed\shown(array_merge($u, $nm));
    \Agreed\shown(array_merge($n, ...$ll));
    
    
  }
}
