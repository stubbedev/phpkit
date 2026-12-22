<?php
namespace Agreed\Templatebounds;
abstract class Mo {}
class Pi extends Mo { use Tr; }
class NotMo { use Tu; }
/** @template T of Mo */
class Bu {}
/** @template TK of array-key
 * @template TV of Mo */
class Co { 
  /** @template M
   * @param callable(TV): M $c
   * @return static<TK, M> */
  function map(callable $c) { throw new \Exception; }
}
trait Tr {
  /** @return Bu<static> */ function a() { throw new \Exception; }
  /** @return Bu<$this> */ function b() { throw new \Exception; }
  /** @param Bu<static> $x */ function c($x): void { }
}
trait Tu {
  /** @return Bu<static> */ function a() { throw new \Exception; }
}
trait Un {
  /** @return Bu<static> */ function a() { throw new \Exception; }
}
class Mi {
  /** @param Co<Mo> $c */ function q($c): void {}
  /** @param Co<int, NotMo> $c */ function r($c): void {}
  /** @param Co<Mo, Mo> $c */ function s($c): void {}
}
/** @template TK of array-key
 * @template TV
 * @implements \IteratorAggregate<TK, TV> */
class It implements \IteratorAggregate { function getIterator(): \Iterator { throw new \Exception; }
  /** @template M
   * @param callable(TV): M $c
   * @return static<TK, M> */
  function map(callable $c) { throw new \Exception; } }
/** @template TK of array-key
 * @template TV of Mo
 * @extends It<TK, TV> */
class Ie extends It {
  /** @template M
   * @param callable(TV): M $c
   * @return It<TK, M>|static<TK, M> */
  function map(callable $c) { throw new \Exception; }
  /** @template M
   * @param callable(TV): M $c
   * @return static<TK, M>|It<TK, M> */
  function map2(callable $c) { throw new \Exception; }
  /** @template M
   * @param class-string<Ie<Mo>> $c
   * @param Ie<Mo> $d
   * @param It<Mo> $e
   * @return static<TK, M>|null */
  function map3($c, $d, $e) { throw new \Exception; }
}
trait Ps { /** @var Bu<static>|null */ public $p; /** @var Bu<self>|null */ public $q; }
class Pu { use Ps; }
class Pm extends Mo { use Ps; }
class UsesUn { use Un; }
