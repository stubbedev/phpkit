<?php
namespace Boundtemplates;
use function PHPStan\dumpType;
/** @template T */
class Box { /** @param T $v */ function __construct(public $v) {} }
/** @template T of int */
class BoxI { /** @param T $v */ function __construct(public $v) {} }
/** @template T of object */
class BoxO { /** @param T $v */ function __construct(public $v) {} }
/** @template V */
class BoxV { /** @param V $v */ function __construct(public $v) {} }
/** @template T
 *  @template U */
class Two { /** @param T $v */ function __construct(public $v) {} }
/** @template T */
class Plain { }
/** @template T of object
 * @param class-string<T> $c
 * @return T */
function make(string $c) { throw new \Exception; }
/** @template T
 * @param class-string<T> $c
 * @return T */
function makem(string $c) { throw new \Exception; }
/** @template T of object
 * @param class-string<T> $c
 * @param T $d
 * @return T */
function make2(string $c, $d) { throw new \Exception; }
/** @template T of object
 * @param T $c
 * @return T */
function obj($c) { throw new \Exception; }
/** @template T of Box
 * @param class-string<T> $c
 * @return T */
function makeb(string $c) { throw new \Exception; }
/** @param class-string<Box> $s
 *  @param class-string<Box<int>> $u */
function names(string $s, string $u, Box $b): void {
  dumpType(make(Box::class));
  dumpType(make(BoxI::class));
  dumpType(make(BoxO::class));
  dumpType(make(BoxV::class));
  dumpType(make(Two::class));
  dumpType(make(Plain::class));
  dumpType(makem(Box::class));
  dumpType(make2(Box::class, new Box(1)));
  dumpType(makeb(Box::class));
  dumpType(make($s));
  dumpType(make($u));
  dumpType(make('Boundtemplates\Box'));
  dumpType(obj($b));
}
