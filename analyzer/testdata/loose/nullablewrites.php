<?php
namespace Nullablewrites;
final class Nothing {}
/** @param Nothing $type */
function show($type): void {}
class U { /** @var int<0, 5> */ public int $p = 0; public string $s = ''; }
class H {
  private ?U $u = null;
  private U|int $ui = 1;
  public function a(?U $u, U|int $ui): void {
    $u->p = 9; $u->s = 1;
    $u->p++;
    $u->p += 7;
    $ui->p = 9;
    $ui->p++;
    $this->u->p = 9;
    $this->u->p++;
    $this->u->s .= 'a';
    $u->s = [];
    $this->ui->p--;
    if ($u) { $u->p++; $u->p = 9; }
  }
  /** @param array<mixed> $a
   * @param mixed $e
   * @param mixed $m */
  public function b(array $a, $e, $m, array $n, object $ob): void {
    foreach ($a as $a[$e]) {}
    foreach ($a as $q => $a[$e]) { echo $q; }
    foreach ($a as $a[$e] => $z) { echo $z; }
    foreach ($a as [$n[$e], $w]) { echo $w; }
    foreach ($a as [$e => $w2]) { echo $w2; }
    foreach ($a as $n[$ob]) {}
    [$n[$e]] = $a;
    $n[$e] = 1;
    foreach ($a as &$n[$e]) {}
  }
}
/** @property int $magic */
class G { public function __get(string $n): mixed { return 1; } public function __set(string $n, mixed $v): void {} }
#[\AllowDynamicProperties] class Dyn {}
/** @template T
 * @template Q */ class EP { /** @param T $a
 * @param Q $b */ public function __construct($a = null, $b = null) {} }
function g(G $g, \stdClass $st, Dyn $d): void {
  echo $st->magic; echo $g->magic; echo $g->other; echo $d->zz; strlen($st->magic); strlen($g->other); strlen($d->zz);
  $o = new class([], []) extends EP {};
  $o = new class extends EP {};
  show($st->magic); show($g->other);
}
/** @extends EP<int, int> */ class EE extends EP {}
class EF extends EP {}
