<?php
namespace Agreed\Constructedproperties;
interface A {}
interface B extends A { public function only(): int; }
class Kept { private readonly A $a; private A $w; protected readonly A $p; private readonly int $i;
 public function __construct(B $b) { $this->a = $b; $this->w = $b; $this->p = $b; $this->i = 5; }
 public function a(): int { return $this->a->only(); }
 public function w(): int { return $this->w->only(); }
 public function p(): int { return $this->p->only(); }
 public function i(): void { if ($this->i === 5) { echo 1; } }
 public function c(): \Closure { return function (): int { return $this->a->only(); }; }
 public static function other(self $o): int { return $o->a->only(); } }
final class Either { private readonly A $a; private readonly A $c;
 public function __construct(B $b, A $d) { if (rand()) { $this->a = $b; } else { $this->a = $d; } $this->c = $b; }
 public function f(): int { return $this->a->only() + $this->c->only(); } }
class Tested { public function __construct(private readonly A $a) { if (!$a instanceof B) { throw new \Exception; } } public function f(): int { return $this->a->only(); } }
class Property { public function __construct(private readonly A $a) { if (!$this->a instanceof B) { throw new \Exception; } } public function f(): int { return $this->a->only(); } }
class Woken { private readonly A $a; public function __construct(B $b) { $this->a = $b; } public function f(): int { return $this->a->only(); }
 /** @return array<string, mixed> */ public function __serialize(): array { return []; } /** @param array<string, mixed> $d */ public function __unserialize(array $d): void { $this->a = new class implements A {}; } }
abstract class Base { protected readonly A $a; abstract public function make(): B; public function __construct() { $this->a = $this->make(); } public function f(): int { return $this->a->only(); } }
class Sub extends Base { public function make(): B { throw new \Exception; } public function g(): int { return $this->a->only(); } }
class Captured { private readonly A $a; private A $w; public readonly ?A $n;
 public function __construct(A $b) { $this->a = $b; $this->w = $b; $this->n = $b; }
 public function f(): int { if ($this->a instanceof B && $this->w instanceof B) { $f = function () { return $this->a->only() + $this->w->only(); }; $g = fn () => $this->a->only() + $this->w->only(); return $f() + $g(); } return 0; }
 public function z(): \Closure { return function (): int { return $this->n !== null ? 1 : 2; }; } }
