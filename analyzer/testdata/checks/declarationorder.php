<?php

namespace Declarationorder\Case1;

class A { public function m(): B { return new C; } }
class B extends A { public function m(): C { return new C; } }
class C extends B {}

namespace Declarationorder\Case2;

interface I { public function m(): I; }
class B implements I { public function m(): C { return new C; } }
class C extends B {}

namespace Declarationorder\Case3;

interface I { public function m(): ?I; }
abstract class B implements I { public function m(): C|null { return new C; } }
final class C extends B {}

namespace Declarationorder\Case4;

interface I { public function m(): object; }
abstract class B implements I { public function m(): C { return new C; } }
final class C extends B {}

namespace Declarationorder\Case5;

interface I { public function m(): I; }
class D implements I { public function m(): E { return new E; } }
class E implements I { public function m(): D { return new D; } }
class F implements I { public function m(): G { return new G; } }
class G implements I { public function m(): I { return $this; } }

namespace Declarationorder\Case6;

interface I { public function m(I $x); }
class B implements I { public function m(I $x) {} }
class P implements J { public function m(Q $x) {} }
interface J { public function m(R $x); }
class Q {}
class R extends Q {}

namespace Declarationorder\Case7;

interface I { public function m(): I; }
if (true) {
class B implements I { public function m(): C { return new C; } }
class C extends B {}
}

namespace Declarationorder\Case9;

interface I { public function m(): I; }
class B implements I { public function m(): C { return new C; } }
class C2 extends B {}
class C implements I { public function m(): C2 { return new C2; } }
