<?php
namespace ThisNarrowing;
interface I {}
class A { public function m(): void {
  if ($this instanceof B) { var_dump($this); $this->only(); } else { var_dump($this); }
  if ($this instanceof F) { var_dump($this); }
  if ($this instanceof I) { var_dump($this); }
  if ($this instanceof U) { var_dump($this); }
  if ($this instanceof A) { var_dump($this); }
  if ($this instanceof static) { var_dump($this); }
  if (!$this instanceof B) { return; }
  var_dump($this);
 }
 public function g(): void {
  if (get_class($this) === B::class) { var_dump($this); }
  if (get_class($this) === A::class) { var_dump($this); }
  if (get_class($this) === U::class) { var_dump($this); }
  if ($this::class === B::class) { var_dump($this); }
  if (get_class($this) === self::class) { var_dump($this); }
  if (get_class($this) !== B::class) { var_dump($this); return; }
  var_dump($this);
 }
 /** @param static $s */
 public function h($s): void {
  if ($s instanceof B) { var_dump($s); }
  if (get_class($s) === B::class) { var_dump($s); }
  if (is_a($this, B::class)) { var_dump($this); }
  if ($s === $this) { var_dump($s); }
  $b = new B; if ($b === $this) { var_dump($b); var_dump($this); }
  if ($b == $this) { var_dump($b);}
 }
 public function n(): string { return match (true) { $this instanceof B => 'b', $this instanceof F => 'f', default => 'x' }; }
 public function o(): string { return match (get_class($this)) { B::class => 'b', F::class => 'f', default => 'x' }; }
}
class B extends A { public function only(): void {} public function k(): void { if ($this instanceof A) { var_dump($this); } if ($this instanceof F) { var_dump($this); } } }
final class F extends A { public function k(): void { if ($this instanceof F) { var_dump($this); } if (get_class($this) === F::class) { var_dump($this); } } }
class U {}
abstract class Abs { public function m(): void { if ($this instanceof C1) { var_dump($this); $this->z(); } } }
class C1 extends Abs { public function z(): void {} }
/** @template T */ class Gen { public function m(): void { if ($this instanceof GenS) { var_dump($this); } } }
/** @extends Gen<int> */ class GenS extends Gen {}
trait Tr { public function t(): void { if ($this instanceof B) { $this->only(); var_dump($this); } } }
class Uses { use Tr; } class Uses2 extends B { use Tr; }
