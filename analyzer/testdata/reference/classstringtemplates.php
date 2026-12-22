<?php
namespace Classstringtemplates;
use function PHPStan\dumpType;
/** @template T */
class Box { /** @param T $v */ function __construct(public $v) {} }
/** @template T of object
 * @param class-string<T> $c
 * @return T */
function make(string $c) { throw new \Exception; }
/** @template T
 * @template U
 */
final class Fin {
  /** @return static */
  function h() { return $this; }
}
/** @template T
 * @param T $c
 * @return Box<T> */
function box($c) { return new Box($c); }
function a(): void { dumpType(make(Box::class)); }
function b(): void { dumpType(box(new Box(1))); }
function c(): void { dumpType(make(Fin::class)); dumpType(make(Box::class)); }
function d(): void { dumpType(make(Box::class)); dumpType(make(Fin::class)); }
/** @param Box<int> $b */
function e(Box $b): void { dumpType($b); }
