<?php
namespace ObjectItems;
/** @template T
 * @implements \ArrayAccess<int, T> */
class Box implements \ArrayAccess {
  /** @param T $t */
  function __construct(private $t) {}
  function offsetExists(mixed $o): bool { return true; }
  /** @return T */
  function offsetGet(mixed $o): mixed { return $this->t; }
  function offsetSet(mixed $o, mixed $v): void {}
  function offsetUnset(mixed $o): void {}
}
function a(object $o): string { $a = new \ArrayObject($o); return $a['x']; }
function b(object $o): string { $a = new \ArrayObject($o); return $a->offsetGet('x'); }
/** @param mixed $o */
function c($o): string { $a = new Box($o); return $a[1]; }
/** @param array<string, mixed> $o */
function d(array $o): string { $a = new \ArrayObject($o); return $a['x']; }
function e(array $o): string { $a = new \ArrayObject($o); return $a['x']; }
function f(\ArrayObject $a): string { return $a['x']; }
function g(\__PHP_Incomplete_Class $o): string { $a = new \ArrayObject($o); return $a['x']; }
function h(): string { $a = new \ArrayObject(); return $a['x']; }
function i(object $o): string { $a = new \ArrayObject($o); foreach ($a as $v) { return $v; } return ''; }
function j(object $o): string { $a = new \ArrayIterator($o); return $a['x']; }
