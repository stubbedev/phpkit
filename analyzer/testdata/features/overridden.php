<?php
namespace Features\Inheritance;
trait T1 { public function f(): void {} public function g(): void {} abstract function h(): void; private function p(): void {} public int $x = 1; }
class P { use T1; function h(): void {} }
class C extends P {
  #[\Override] public function f(): void {}
  #[\Override] public function p(): void {}
  #[\Override] public int $x = 2;
}
class G extends C { #[\Override] public function g(): void {} }
trait T2 { #[\Override] public function f(): void {} #[\Override] public function nope(): void {} #[\Override] public int $x = 2; #[\Override] public function count(): int { return 1; } }
class D extends P { use T2; }
class E2 implements \Countable { use T2; public function f(): void {} }
interface I { function i(): void; } interface J extends I { #[\Override] function i(): void; #[\Override] function j(): void; }
class U2 { use T1; #[\Override] function h(): void {} #[\Override] function g(): void {} }
/** @method void magic() */ class M {} class N extends M { #[\Override] function magic(): void {} }
abstract class Ab extends \Exception { #[\Override] function __toString(): string { return ''; } #[\Override] function __get(string $n): int { return 1; } }
