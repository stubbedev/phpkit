<?php
namespace Rules\AppendReads;
/** @param array<mixed> $x */
function taker(array &$x): void { $x[] = 1; }
/** @param array<int, array<mixed>> $a */
function all(array $a, object $o): void {
  echo $a[];
  $c = $a[];
  taker($a[]);
  $b = [&$a[]];
  $a[][] = 1;
  $a[]['x']['y'] = 1;
  $o->p[] = 1;
  $o->p[]['x'] = 2;
  $a['x'][] = 1;
  foreach ($a[] as $z) {}
  list('a' => $a[]) = ['a' => 1];
  unset($a[]['x']);
  $c = &$a[];
  [$a[], $q] = [1, 2];
  $a[] .= 'x';
  $a[]++;
  $a[] ??= 1;
  unknown($a[]);
}
function &r(array &$a): mixed { return $a[]; }
