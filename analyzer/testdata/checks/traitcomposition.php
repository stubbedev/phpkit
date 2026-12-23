<?php

namespace TraitComposition\Case1;

trait T { public function cases() {} }
enum E { use T; case A; }

namespace TraitComposition\Case2;

trait T { public function from() {} }
enum E: int { use T; case A = 1; }

namespace TraitComposition\Case3;

trait T { public function __get($n) {} }
enum E { use T; case A; }

namespace TraitComposition\Case4;

trait T { public static function __callStatic($n, $a) {} }
enum E { use T; case A; }

namespace TraitComposition\Case5;

trait T { public function __invoke() {} }
enum E { use T; case A; }

namespace TraitComposition\Case6;

trait T { public static $p; }
enum E { use T; case A; }

namespace TraitComposition\Case7;

trait T { public static $p; }
readonly class C { use T; }

namespace TraitComposition\Case8;

trait T { public readonly int $p; }
readonly class C { use T; }

namespace TraitComposition\Case9;

trait T { const A = 1; }
class C { const A = 1; use T; }

namespace TraitComposition\Case10;

trait T { const A = 1; }
class C { const A = 2; use T; }

namespace TraitComposition\Case11;

trait T { const A = 1; }
trait U { const A = 1; }
class C { use T, U; }

namespace TraitComposition\Case12;

trait T { const A = 1; }
trait U { const A = 2; }
class C { use T, U; }

namespace TraitComposition\Case13;

trait T { const A = 1; }
trait U { const A = 2; }
class C { use T, U; const A = 1; }

namespace TraitComposition\Case14;

trait T { const A = 1; }
trait U { use T; }
class C { use U; const A = 2; }

namespace TraitComposition\Case15;

trait T { final const A = 1; }
class P { use T; }
class C extends P { const A = 1; }

namespace TraitComposition\Case16;

trait T { const A = 1; }
class P { use T; }
class C extends P { const A = 2; }

namespace TraitComposition\Case17;

trait T { const A = 1; }
class P { use T; }
class C extends P { private const A = 2; }

namespace TraitComposition\Case18;

trait T { function f() {} }
trait U { function f() {} }
class C { use T, U; }

namespace TraitComposition\Case19;

trait T { function f() {} }
trait U { function f() {} }
class C { use T, U; function f() {} }

namespace TraitComposition\Case20;

trait T { function f() {} }
trait U { function F() {} }
class C { use T; use U; }

namespace TraitComposition\Case21;

trait T { function f() {} }
trait U { abstract function f(); }
class C { use T, U; }

namespace TraitComposition\Case22;

trait T { function f() {} }
trait U { abstract function f(); }
class C { use U, T; }

namespace TraitComposition\Case23;

trait T { function f() {} }
trait U { use T; }
trait V { use T; }
class C { use U, V; }

namespace TraitComposition\Case24;

trait T { function f() {} }
trait U { use T { f as private; } }
trait V { use T; }
class C { use U, V; }

namespace TraitComposition\Case25;

trait T { function f() {} }
class C { use T, T; }

namespace TraitComposition\Case26;

trait T { function f() {} function g() {} }
class C { use T { f as g; } }

namespace TraitComposition\Case27;

trait T { function f() {} }
trait U { function f() {} }
trait V { use T, U; }

namespace TraitComposition\Case28;

trait T { function f() {} }
trait U { function f() {} }
class C { use T, U { T::f insteadof U; U::f as g; } }

namespace TraitComposition\Case29;

trait T { function f() {} }
trait U { function f() {} }
class C { use T, U { T::f insteadof U; f as g; } }

namespace TraitComposition\Case30;

trait T { function f() {} }
class C { use T { g as h; } }

namespace TraitComposition\Case31;

trait T { function f() {} }
class C { use T { g as private; } }

namespace TraitComposition\Case32;

trait T { function f() {} }
class C { use T { T::g as h; } }

namespace TraitComposition\Case33;

trait T { function f() {} }
trait U { function f() {} }
class C { use T { U::f as g; } }

namespace TraitComposition\Case34;

class One {}
trait T { function f() {} }
class C { use T { One::f as g; } }

namespace TraitComposition\Case35;

trait T { function f() {} }
class C { use T { Nope::f as g; } }

namespace TraitComposition\Case36;

trait T { function f() {} }
trait U {}
class C { use T, U { T::f insteadof U; } }

namespace TraitComposition\Case37;

trait T { function f() {} }
trait U {}
class C { use T, U { T::f insteadof U, U; } }

namespace TraitComposition\Case38;

trait T { function f() {} }
trait U {}
class C { use T, U { T::f insteadof U; T::f insteadof U; } }

namespace TraitComposition\Case39;

trait T { function f() {} }
trait U {}
class C { use T, U { T::f insteadof T; } }

namespace TraitComposition\Case40;

trait T { function f() {} }
trait U {}
class C { use T, U { U::f insteadof T; } }

namespace TraitComposition\Case41;

trait T { function f() {} }
trait U {}
class C { use T { T::f insteadof U; } }

namespace TraitComposition\Case42;

trait T { function f() {} }
trait U { function f() {} }
class C { use T { f as g; } use U { T::f insteadof U; } }

namespace TraitComposition\Case43;

trait T { private function f() {} }
trait U { private function f() {} }
class C { use T, U; }

namespace TraitComposition\Case44;

trait T { static $a = 1; function f() {} }
trait U { static $a = 1; }
class C { use T, U; }

namespace TraitComposition\Case45;

trait T { public function f(): static { return $this; } }
class C { use T { f as private g; f as protected; } }

namespace TraitComposition\Case46;

interface I { const A = 1; }
interface J { const A = 1; }
class C implements I, J {}
