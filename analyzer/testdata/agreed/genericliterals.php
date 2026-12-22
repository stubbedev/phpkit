<?php
namespace Agreed\Genericliterals;
class Id {}
/** @template K of object
 * @template V */
class Box { }
/** @template V */
class One { }
/** @template N of object
 * @template X
 * @param Box<N, X> $b
 * @param N $n */
function both(Box $b, object $n): void {}
/** @template X
 * @param One<X> $b */
function one(One $b): void {}
/** @template X
 * @param One<X> $b
 * @return X */
function oner(One $b) { throw new \Exception; }
/** @template X
 * @param One<X> $b
 * @param X $x */
function onex(One $b, $x): void {}
class H {
  /** @var Box<Id, true> */ public Box $a;
  /** @var One<true> */ public One $b;
  /** @var One<5> */ public One $c;
  /** @var One<array{a: 5}> */ public One $d;
  /** @var One<'x'> */ public One $e;
  /** @var \SplObjectStorage<Id, 5> */ public \SplObjectStorage $q;
  /** @var One<5|'x'> */ public One $f;
  function a(Id $i): void { both($this->a, $i); one($this->b); one($this->c); \Agreed\shown(oner($this->c)); one($this->d); one($this->e); onex($this->c, 5);
  onex($this->c, 6); onex($this->e, 'y'); one($this->f); }
}
