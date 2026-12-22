<?php
namespace Existingmethods;
final class Nothing {}
/** @param Nothing $type */
function show($type): void {}
class R { public mixed $m; public $u; /** @var mixed */ public $d;
  public ?\Closure $c = null;
  /** @param mixed $x
    * @param array<string, mixed> $arr */
  public function a($x, $n, string|object $so, string $s, ?R $r, callable $cc, $z, array $arr, array $plain): void {
    if (method_exists($x, 'foo')) { show($x); $x->foo(); $x->bar(); show($x->foo()); }
    if (method_exists($n, 'foo')) { show($n); $n->foo(); $n->foo(...); }
    if (method_exists($so, 'foo')) { show($so); $so->foo(); $so::foo(); }
    if (method_exists($s, 'foo')) { show($s); $s::foo(); }
    if (method_exists($r, 'foo')) { show($r); $r->foo(); }
    if (method_exists($z, '__toString')) { show($z); }
    if (method_exists($z, '__invoke')) { show($z); $z->__invoke(); $z(); }
    if (property_exists($x, 'foo')) { show($x); show($x->foo); }
    if (!method_exists($x, 'foo')) { show($x); }
    $h = method_exists($x, 'foo'); if ($h) { show($x); $x->foo(); }
  }
  public function e($x, $n, array $plain): void {
    show($this->m); $this->m->foo(); $this->u->foo(); $this->d->foo();
    call_user_func($this->c)->foo();
    if (\is_string($this->d)) { $q = new $this->d(); } elseif ($this->d instanceof \Closure) { $q = $this; } else { $q = $this->d; }
    show($q); $q->foo();
    if (\is_string($this->u)) { $q = new $this->u(); } elseif ($this->u instanceof \Closure) { $q = $this; } else { $q = $this->u; }
    show($q); $q->foo();
    $v = $n ? $this->m : $n; $v->foo();
    foreach ($plain as $p) { $p->foo(); }
    if ($this->d->foo instanceof R) { show($this->d->foo); $this->d->foo->bar; }
    ($this->c)()->foo();
    $k = fn () => 1; $k()->foo();
  }
}
