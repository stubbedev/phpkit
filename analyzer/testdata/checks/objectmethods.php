<?php
namespace ObjectMethods;
function a(object $o): mixed { return $o->bump(); }
/** @template T of object
 * @param T $o */
function b(object $o): mixed { return $o->bump(); }
function c(object $o): mixed { return (fn() => $o->bump())(); }
function d(object $o): void { $o->bump(); }
function f(object $o): mixed { $o->n = 5; return $o->bump(); }
function g(object $o): mixed { if (method_exists($o, 'bump')) { return $o->bump(); } return 1; }
/** @template T of object
 * @param T $o */
function h(object $o): mixed { $o->n = 5; return (fn() => $o->bump())(); }
/** @template T of object
 * @param T $o */
function i(object $o): mixed { if (method_exists($o, 'bump')) { return $o->bump(); } return 1; }
interface HasBump { public function bump(): int; }
/** @template T of object
 * @param T $o */
function j(object $o): mixed { if ($o instanceof HasBump) { return $o->bump(); } return 1; }
/** @template T of HasBump
 * @param T $o */
function k(object $o): mixed { return $o->bump(); }
/** @template T of object
 * @param T&HasBump $o */
function l(object $o): mixed { return $o->bump(); }
/** @template T of object
 * @param class-string<T> $c */
function m(string $c): mixed { return (new $c())->bump(); }
/** @template T of object
 * @param T $o */
function n(object $o): mixed { return is_callable([$o, 'bump']) ? $o->bump() : 1; }
