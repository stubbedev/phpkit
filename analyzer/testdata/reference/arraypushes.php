<?php
namespace Arraypushes;
use function PHPStan\dumpType;
class C { /** @var list<int> */ public array $l = [];
  /** @param list<int> $l
   * @param array<string, int> $m
   * @param array<int, int> $im
   * @param array{a: int} $sh
   * @param list<string> $ls
   * @param array{x: int, y?: string} $opt */
  function a(array $l, array $m, array $im, array $sh, array $ls, array $opt, string $s, mixed $mi, $un, string|array $sa): void {
    $x = []; array_push($x, 1); dumpType($x);
    $x = []; array_unshift($x, $s, 2); dumpType($x);
    $x = [1, 2]; array_push($x, 'a'); dumpType($x);
    $x = [1, 2]; array_unshift($x, 'a'); dumpType($x);
    $x = $l; array_push($x, $s); dumpType($x);
    $x = $l; array_unshift($x, $s); dumpType($x);
    $x = $m; array_push($x, $s); dumpType($x);
    $x = $m; array_unshift($x, $s); dumpType($x);
    $x = $im; array_push($x, $s); dumpType($x);
    $x = $im; array_unshift($x, $s); dumpType($x);
    $x = $sh; array_push($x, $s); dumpType($x);
    $x = $sh; array_unshift($x, $s); dumpType($x);
    $x = $opt; array_push($x, $s); dumpType($x);
    $x = $l; array_push($x, ...$ls); dumpType($x);
    $x = []; array_push($x, ...$ls); dumpType($x);
    $x = $l; array_push($x, ...[1, 'b']); dumpType($x);
    $x = [5]; array_push($x, ...[1, 'b']); dumpType($x);
    $x = $l; array_unshift($x, ...$ls); dumpType($x);
    $x = $l; array_push($x, ...$m); dumpType($x);
    $x = []; foreach ($ls as $v) { array_push($x, $v); } dumpType($x);
    $x = []; foreach ($ls as $v) { array_unshift($x, $v); } dumpType($x);
    array_push($this->l, 5); dumpType($this->l);
    array_push($mi, 5); dumpType($mi);
    array_push($un, 5); dumpType($un);
    array_push($sa, 5); dumpType($sa);
    $x = ['k' => []]; array_push($x['k'], 5); dumpType($x);
    $x = $l; array_push($x); dumpType($x);
    $x = []; array_push($x, $mi); dumpType($x);
  }
}
