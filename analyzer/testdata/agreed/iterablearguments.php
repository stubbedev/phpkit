<?php
namespace Agreed\Iterablearguments;
class Defaults { /** @param iterable<mixed>|\stdClass $values */ public function set(array|object $values): void {}
 /** @param iterable<mixed>|\stdClass $values */ public function narrow(array|\stdClass $values): void {} }
interface Handler {}
/** @param class-string<Handler>|null $t */ function handles(?string $t): void {}
/** @param class-string $t */ function named(string $t): void {}
function texts(): void { handles('\\Agreed\\Iterablearguments\\Handler'); handles('Agreed\\Iterablearguments\\Handler'); handles('\\Agreed\\Iterablearguments\\Defaults'); named('\\ArrayObject'); named('\\Nosuch'); }
/** @template T */ class Bx { /** @var list<T> */ public array $v = []; }
/** @param Bx<object> $b */ function wo(Bx $b): void { echo count($b->v); }
/** @param Bx<\ArrayObject> $b */ function wa(Bx $b): void { echo count($b->v); }
/** @param Bx<mixed> $b */ function wm(Bx $b): void { echo count($b->v); }
/** @template T of object
 * @template R of \ArrayObject
 * @template W
 * @param Bx<T> $t
 * @param Bx<R> $u
 * @param Bx<W> $v
 * @param Bx<\ArrayObject> $a
 * @param Bx<object> $o */
function f(Bx $t, Bx $u, Bx $v, Bx $a, Bx $o): void { wo($t); wo($u); wo($v); wo($a); wo($o); wa($u); wm($t); wm($v); wa($o); wa($t); }
/** @template T of object
 * @param Bx<T> $b
 * @param Bx<object> $o
 * @return Bx<T> */
function g(Bx $b, Bx $o): Bx { return $o; }
class D { 
  /** @template T of object
   * @param \ReflectionClass<T>|null $c
   * @param T $o
   * @return class-string<T> */
  protected function cr(?\ReflectionClass $c, $o) { $this->gen($c); throw new \Exception; }
  /** @param \ReflectionClass<object>|null $c */
  protected function gen(?\ReflectionClass $c): void { }
 }
class CD extends D {
  protected function cr(?\ReflectionClass $c, $o) { $this->gen($c); $this->ob($o); if ($c) { $this->gen($c); } return parent::cr($c, $o); }
  function ob(object $o): void { } }
