<?php

namespace Rules\ConditionalTypes;

class H {}

final class C {
 /**
  * @template T of int
  * @param T $a
  * @return (T is int ? 1 : 2)
  */
 public function a($a) { return 1; }
 /**
  * @template T of int
  * @param T $a
  * @return (T is string ? 1 : 2)
  */
 public function b($a) { return 2; }
 /**
  * @template T
  * @param T $a
  * @return (T is string ? 1 : 2)
  */
 public function c($a) { return 2; }
 /**
  * @return ($a is string ? 1 : 2)
  */
 public function d(int $a) { return 2; }
 /**
  * @return ($a is not string ? 1 : 2)
  */
 public function e(int $a) { return 1; }
 /**
  * @return (int is string ? 1 : 2)
  */
 public function f(int $a) { return 2; }
 /**
  * @return (Nope is string ? 1 : 2)
  */
 public function g(int $a) { return 2; }
 /**
  * @return ($b is string ? 1 : 2)
  */
 public function h(int $a) { return 2; }
 /**
  * @param ($b is int ? string : int) $a
  * @return ($a is int ? 1 : 2)
  */
 public function i($a, int $b) { return 2; }
 /** @return ($a is int ? 1 : ($b is int ? 2 : 3)) */
 public function k(int $a, $b) { return 1; }
 /** @return array<($a is int|string ? 1 : 2)> */
 public function l(int $a) { return [1]; }
 /** @return ($a is positive-int ? 1 : 2) */
 public function m(int $a) { return 1; }
 /** @return ($a is H ? 1 : 2) */
 public function n(H $a) { return 1; }
 /** @return ($a is array ? 1 : 2) */
 public function o(array $a) { return 1; }
 /** @return ($a is Nope ? 1 : 2) */
 public function p(array $a) { return 2; }
 /** @return ($a is 'x' ? 1 : 2) */
 public function q(string $a = 'x') { return 2; }
 /** @return ($a is mixed ? 1 : 2) */
 public function r($a) { return 1; }
 /** @return ($a is int ? 1 : 2) */
 public function s(int ...$a) { return 1; }
 /** @return ($a is int ? 1 : 2) */
 public function t(?int $a) { return 1; }
}
/** @return ($a is int ? 1 : 2) */
function checked(int $a) { return $a > 0 ? 1 : 2; }
/**
 * @template T of object
 * @param class-string<T> $a
 * @return (T is \Countable ? 1 : 2)
 */
function possible(string $a) { return $a === '' ? 1 : 2; }
