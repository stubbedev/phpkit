<?php
namespace Explicitelements;
class U {
  /** @return array */
  function r() { return [1]; }
  function rn(): array { return [1]; }
  /** @return array */
  function rd() { return $this->rn(); }
  /** @return array */
  function rdn(): array { return $this->rn(); }
  /** @return mixed[] */
  function rm() { return $this->rn(); }
  /** @param array $doc */
  public function a($doc, array $nat) {
    [$x, $y] = $this->r(); $z = strlen($x);
    [$x, $y] = $this->rd(); $z = strlen($x);
    [$x, $y] = $this->rdn(); $z = strlen($x);
    [$x, $y] = $this->rn(); $z = strlen($x);
    [$x, $y] = $this->rm(); $z = strlen($x);
    [$x, $y] = $doc; $z = strlen($x);
    [$x, $y] = $nat; $z = strlen($x);
    $q = $this->r(); [$x, $y] = $q; $z = strlen($x);
    $q = $this->r(); $z = strlen($q[0]);
    $z = strlen($this->r()[0]);
    foreach ($this->r() as $v) { $z = strlen($v); }
    foreach ($this->rn() as $v) { $z = strlen($v); }
    foreach ($this->rn() as [$v]) { $z = strlen($v); }
    foreach ($this->rn() as $k => $v) { $z = strlen($k); }
    ['a' => $x] = $this->r(); $z = strlen($x);
    ['a' => ['b' => $x]] = $this->r(); $z = strlen($x);
    if (is_array($nat)) { $z = strlen($nat[0]); foreach ($nat as $k => $v) { $z = strlen($v); $z = strlen($k); } }
    if (is_array($doc)) { $z = strlen($doc[0]); }
    if (is_iterable($doc)) { $z = strlen($doc[0]); }
    if (is_countable($doc)) { $z = strlen($doc[0]); }
    if (is_array($doc[0])) { $z = strlen($doc[0][1]); }
    if (is_array($doc[0]) || is_string($doc[0])) { $z = strlen($doc[0][1]); }
  }
  public function c($im, mixed $m): void {
    $d = (array) $im; $z = strlen($d[0]);
    $d = $im ?: []; $z = strlen($d[0]);
    if (!is_array($im)) { return; } $z = strlen($im[0]); foreach ($im as $k => $v) { $z = strlen($v); }
    if (is_object($m)) { $z = strlen($m->x); $z = strlen($m->x()); }
    if (is_callable($m)) { $z = strlen($m()); }
    $f = function ($a, $b = 1, ...$c) { $z = strlen($a); return $a; }; $z = strlen($f(1));
    $f = fn ($a) => $a; $z = strlen($f($m));
  }
}
