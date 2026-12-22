<?php
namespace Calledcallables;
final class Nothing {}
/** @param Nothing $type */
function show($type): void {}
class R { /** @var mixed */ public $d; public ?\Closure $c = null; public \Closure $c2; public $u;
  public function e($n): void {
    call_user_func($this->c)->foo();
    call_user_func($this->c2)->foo();
    ($this->c2)()->foo();
    call_user_func_array($this->c2, [])->foo();
    if ($n) { $q = $this; } else { $q = $this->d; }
    $q->foo();
    if ($n) { $q = $n; } else { $q = $this->d; }
    $q->foo();
    if ($n) { $q = new $n(); } else { $q = $this->d; }
    $q->foo();
    if ($n) { $q = new $this->d(); } else { $q = 1; }
    $q->foo();
    if (\is_string($this->d)) { $q = new $this->d(); $q->foo(); show($q); }
    if (\is_string($this->d)) { $q = 1; } elseif ($this->d instanceof \Closure) { $q = $this; } else { $q = $this->d; $q->foo(); }
    $q->foo();
    if ($this->d->foo instanceof R) { echo 1; }
    if ($this->d->foo instanceof R) { echo $this->d->foo->d; }
    if (property_exists($this->d, 'z')) { echo $this->d->z; }
    $n->foo();
  }
}
