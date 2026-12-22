<?php
namespace Rules\SelfOutTypes;
interface Plain {}
trait Tr {}
final class UsesTrait { use Tr; }
/** @template T */
class G {
 /** @self-out self<int> */
 public function a(): void {}
 /** @phpstan-self-out self<int> */
 public function b(): void {}
 /** @phpstan-self-out Plain */
 public function c(): void {}
 /** @phpstan-self-out Tr */
 public function d(): void {}
 /** @phpstan-self-out static<int> */
 public function e(): void {}
 /** @phpstan-self-out H */
 public function f(): void {}
 /** @phpstan-self-out self<int>|null */
 public function g(): void {}
 /** @phpstan-self-out $this */
 public function h(): void {}
 /** @phpstan-self-out G<Tr> */
 public function i(): void {}
 /** @phpstan-self-out self<int>&Plain */
 public function j(): void {}
 /** @phpstan-self-out object */
 public function k(): void {}
 /** @phpstan-self-out int */
 public function l(): void {}
 /** @phpstan-self-out never */
 public function m(): void {}
}
/** @extends G<int> */
class H extends G {}


/** @mixin Tr */
final class Mixed_ {}

function tagged(object $o): void {
  /** @var Tr $o */
  var_dump($o);
  /** @var G<Tr> $p */
  $p = $o;
  var_dump($p);
}
