<?php
namespace Idempotenttemplates;
use function PHPStan\dumpType;
/** @template T
 * @param T $v
 * @return T */
function id($v) { return $v; }
/** @template T
 * @return T */
function none() { throw new \Exception; }
/** @template T of object
 * @param T $v
 * @return T */
function obj($v) { return $v; }
/** @template T
 * @param T $v
 * @param T $w
 * @return T */
function two($v, $w) { return $v; }
/** @template T */
class Box { /** @param T $v */ function __construct(public $v) {} }
class A {
 function a(): int { return id($this->nope()); }
 function b(): int { return none(); }
 function c(): int { return obj($this->nope()); }
 function d(): int { return two($this->nope(), 1); }
 function e(): int { return $this->nope(); }
 function f(): int { return \Nope\Cls::foo(); }
 function g(): int { return \Nope\Cls::foo()->bar(); }
 function h(): int { return id(\Nope\Cls::foo()->bar()); }
 /** @param mixed $m */
 function i($m): int { return $m::class; }
 function j(): void { $b = new Box($this->nope()); dumpType($b); dumpType(two(1, $this->nope())); dumpType([$this->nope()]); }
 function k($m): void { dumpType($m::class); dumpType(id($m::class)); foreach ($this->nope() as $x) { dumpType($x); id($x); } $z = $this->nope(); if ($z) { dumpType($z); id($z); } if ($z !== null) { id($z); } if ($z instanceof A) { id($z); } id($z->foo()); id($z['a']); id($z->p); id((string) $z); id($z ?? 1); id($z ?: 1); id(-$z); id($z . 'a'); }
 function l(object $o, self|\Nope\Cls $u): void { id($o::class); id($u::class); id($o->foo()); id($o::foo()); }
}
