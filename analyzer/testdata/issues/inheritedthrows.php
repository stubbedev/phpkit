<?php
namespace App\InheritedThrows;
class FooException extends \Exception {}
class BarException extends \Exception {}
interface I { /** @throws FooException */ public function a(): void; /** @throws FooException */ public function b(): void; }
class P0 { /** @throws FooException */ public function c(): void {} /** @throws FooException */ private function d(): void {} }
class P1 extends P0 {
    /** Only a description. */
    public function a(): void {}
    public function b(): void {}
    public function c(): void {}
}
class C extends P1 implements I {
    public function a(): void {}
    public function b(): void {}
    public function c(): void {}
    public function d(): void {}
}
trait T { /** @throws FooException */ abstract public function e(): void; public function f(): void {} }
class Q { /** @throws FooException */ public function f(): void {} }
class D extends Q { use T; public function e(): void {} }
class Ctor { /** @throws FooException */ public function __construct() { throw new FooException(); } }
class Ctor2 extends Ctor { public function __construct() { parent::__construct(); } }
class Ctor3 extends Ctor {}
abstract class M { /** @throws \UnhandledMatchError */ abstract public function g(int $x): int; }
class N extends M { public function g(int $x): int { return match ($x) { 1 => 1, 2 => 2 }; } }
/** @extends \ArrayObject<int, int> */
class AO extends \ArrayObject { public function offsetGet(mixed $key): mixed { return 1; } }
function f(C $c, D $d, AO $ao): void {
    try { $c->a(); } catch (BarException $e) {}
    try { $c->b(); } catch (BarException $e) {}
    try { $c->c(); } catch (BarException $e) {}
    try { $c->d(); } catch (BarException $e) {}
    try { $d->e(); } catch (BarException $e) {}
    try { $d->f(); } catch (BarException $e) {}
    try { new Ctor2(); } catch (BarException $e) {}
    try { new Ctor3(); } catch (BarException $e) {}
    try { $ao->offsetGet(1); } catch (BarException $e) {}
}
class Loop1 extends Loop2 { public function m(): void {} }
class Loop2 extends Loop1 { public function m(): void {} }
function loops(Loop1 $l): void { try { $l->m(); } catch (\LogicException $e) {} }
