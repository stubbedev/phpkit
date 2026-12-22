<?php
namespace Callableparams;
use function PHPStan\dumpType;
/** @template H */
class Stack {
  /** @param callable(callable&H): (callable&H) $m */
  function push(callable $m): void {}
  /** @param H&\Countable $m */
  function count($m): void {}
  /** @param H&string $m */
  function str($m): void {}
  /** @return H&int */
  function ret() { throw new \Exception; }
  /** @return H&callable */
  function ret2() { throw new \Exception; }
}
/** @param callable&int $x
 *  @param string&int $y
 *  @param callable&string $z
 *  @param callable&\Countable $w
 *  @param callable&float $v
 *  @param Stack<int> $b
 *  @param Stack<string> $c
 *  @param Stack<\ArrayObject<int,int>> $d */
function run($x, $y, $z, $w, $v, Stack $b, Stack $c, Stack $d, callable $cb): void {
  dumpType($x); dumpType($y); dumpType($z); dumpType($w); dumpType($v);
  $b->push($cb);
  $b->count(1);
  $b->str('a');
  $c->str('a');
  $c->count('a');
  $d->count(new \ArrayObject());
  dumpType($b->ret());
  dumpType($b->ret2());
  dumpType($c->ret());
  $c->push($cb);
}
/** @param object{a: int, b?: string} $o */
function shape($o): void {}
/** @param object{a: int}&\stdClass $o */
function shape2($o): void {}
function std(\stdClass $o): void {}
function objs(array $a, int $i, string $k): void {
  dumpType((object) ['a' => 1]);
  dumpType((object) []);
  dumpType((object) $a);
  dumpType((object) $i);
  dumpType((object) null);
  dumpType((object) [1, 2]);
  dumpType((object) [$k => 1]);
  dumpType((object) ['a' => 1, $k => 1]);
  shape((object) ['a' => 1]);
  shape((object) ['a' => 'x']);
  shape((object) ['b' => 'x']);
  shape2((object) ['a' => 1]);
  shape2((object) ['a' => 's']);
  std((object) ['a' => 1]);
  $o = (object) ['a' => 1, 'n' => ['x' => 1]];
  dumpType($o->a); dumpType($o->n); dumpType($o->zz);
  $o->a = 'x'; dumpType($o->a); dumpType($o);
  $o->q = 1; dumpType($o->q);
  dumpType($o instanceof \stdClass);
  foreach ((object) ['a' => 1] as $kk => $v) { dumpType($kk); dumpType($v); }
  dumpType((array) (object) ['a' => 1]);
  dumpType(clone $o);
  dumpType(isset($o->a));
}
/** @template T */
class Box { /** @param T $v */ function __construct(public $v) {} }
/** @template T of object
 * @param class-string<T> $c
 * @return T */
function make(string $c) { throw new \Exception; }
/** @template T
 * @param T $c
 * @return Box<T> */
function box($c) { return new Box($c); }
/** @template T
 * @template U
 */
final class Fin {
  /** @param T $t
   *  @param U $u */
  function __construct(public $t, public $u) {}
  /** @return static */
  function a() { return new self(1, $this->u); }
  /** @return static */
  function b() { return new self($this->t, $this->u); }
  /** @return static */
  function c() { return new static(1, $this->u); }
  function d(): static { return new self(1, $this->u); }
  /** @return self */
  function e() { return new self(1, $this->u); }
  /** @return $this */
  function f() { return new self(1, $this->u); }
  /** @return static<T, U> */
  function g() { return new self(1, $this->u); }
  /** @return static */
  function h() { return $this; }
}
function names(): void {
  dumpType(make(Box::class));
  dumpType(box(new Box(1)));
  dumpType(box(1));
  dumpType(make(Fin::class));
}
