<?php
namespace Agreed\Versionchecks;
class V { public function __construct(private object $o) {}
 public function a(): string { if (method_exists($this, 'nope')) { return 'a'; } return 'b'; }
 public function b(): string { if (method_exists($this, 'a')) { return 'a'; } return 'b'; }
 public function c(): string { $x = method_exists($this, 'a'); if ($x) { return 'a'; } return 'b'; }
 public function d(): string { if (class_exists(V::class)) { return 'a'; } return 'b'; }
 public function e(): string { if (function_exists('strlen')) { return 'a'; } return 'b'; }
 public function f(): string { if (property_exists($this, 'o')) { return 'a'; } return 'b'; }
 public function g(): string { if (method_exists($this, 'a')) { $z = 1; } else { $z = null; } if ($z !== null) { return 'x'; } return 'b'; }
 public function h(): string { if (is_callable([$this, 'a'])) { return 'a'; } return 'b'; }
 public function i(): string { if ($this instanceof V) { return 'a'; } return 'b'; }
 public function j(string $s): string { if (is_string($s)) { return 'a'; } return 'b'; }
 /** @param list<int> $s */ public function k(array $s): string { if (array_is_list($s)) { return 'a'; } return 'b'; }
 public function l(string $s): string { if (in_array('a', ['a', 'b'], true)) { return 'a'; } return 'b'; }
 public function m(string $s): string { if (is_a($this, V::class)) { return 'a'; } return 'b'; }
 public function n(string $s): string { if (is_subclass_of($this, \Countable::class)) { return 'a'; } return 'b'; }
 /** @param array{a: int} $s */ public function o(array $s): string { if (array_key_exists('a', $s)) { return 'a'; } return 'b'; }
 public function p(): string { if (is_callable('strlen')) { return 'a'; } return 'b'; }
 public function q(): string { if (interface_exists('Countable')) { return 'a'; } return 'b'; }
 public function r(): string { if (defined('PHP_VERSION')) { return 'a'; } return 'b'; }
 public function s(): string { if (extension_loaded('standard')) { return 'a'; } return 'b'; }
 public function t(): string { if (!method_exists($this, 'a')) { return 'a'; } return 'b'; }
}
final class Vf { public function a(): string { if (method_exists($this, 'nope')) { return 'a'; } return 'b'; } }
final class Aware implements \Countable { public function count(): int { return 1; }
 public function isa(): int { if (is_a($this, \Countable::class)) { return 1; } return 2; }
 public function not(): int { if (!is_a($this, \Countable::class)) { throw new \Exception; } return 2; } }
