<?php
namespace Countranges;
final class Nothing {}
/** @param Nothing $type */
function show($type): void {}
final class F {}
class G {}
class C implements \Countable { public function count(): int { return 3; } }
class U {
  /** @param list<int>|false $a
   * @param list<int>|null $b
   * @param iterable<int> $it
   * @param array<int>|F $af
   * @param array<int>|G $ag
   * @param non-empty-array<int>|C $ac
   */
  public function a($a, $b, F $f, G $g, C $c, string $s, mixed $m, $im, iterable $it, \Countable $cc, object $o, $af, $ag, $ac, int|string $is): void {
    show(count($a));
    show(count($b));
    show(count($f));
    show(count($g));
    show(count($c));
    show(count($s));
    show(count($m));
    show(count($im));
    show(count($it));
    show(count($cc));
    show(count($o));
    show(count($af));
    show(count($ag));
    show(count($ac));
    show(count($is));
    show(count(null));
    show(count([1,2]));
    show(count([1,[2]], 1));
    show(count($a, COUNT_RECURSIVE));
    show(sizeof($a));
  }
}
