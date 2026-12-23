<?php

namespace InheritedSignatures\Case1;

trait T { final function f() {} }
class P { use T; }
class C extends P { function f() {} }

namespace InheritedSignatures\Case2;

trait T { function f() {} }
class P { use T { f as final; } }
class C extends P { function f() {} }

namespace InheritedSignatures\Case3;

trait T { function f() {} }
class P { use T { f as final g; } }
class C extends P { function g() {} }

namespace InheritedSignatures\Case4;

trait T { function f(int $a) {} }
class P { use T; }
class C extends P { function f(string $a) {} }

namespace InheritedSignatures\Case5;

trait T { function f(int $a) {} }
class P { use T { f as g; } }
class C extends P { function g(string $a) {} }

namespace InheritedSignatures\Case6;

trait T { function f() {} }
class P { use T; }
class C extends P { private function f() {} }

namespace InheritedSignatures\Case7;

trait T { function f() {} }
class P { use T { f as protected; } }
class C extends P { private function f() {} }

namespace InheritedSignatures\Case8;

trait T { function f() {} }
class P { use T { f as protected; } }
class C extends P { protected function f() {} }

namespace InheritedSignatures\Case9;

trait T { function f(string $a) {} }
class P { function f(int $a) {} }
class C extends P { use T; }

namespace InheritedSignatures\Case10;

trait T { function g(string $a) {} }
class P { function f(int $a) {} }
class C extends P { use T { g as f; } }

namespace InheritedSignatures\Case11;

trait T { function f() {} }
class P { final function f() {} }
class C extends P { use T; }

namespace InheritedSignatures\Case12;

trait T { function g() {} }
class P { final function f() {} }
class C extends P { use T { g as f; } }

namespace InheritedSignatures\Case13;

trait T { function f() {} }
class P { function f() {} }
class C extends P { use T { f as private; } }

namespace InheritedSignatures\Case14;

trait T { private function f() {} }
class P { function f() {} }
class C extends P { use T { f as public; } }

namespace InheritedSignatures\Case15;

trait T { private function f() {} }
interface I { function f(); }
class C implements I { use T { f as public; } }

namespace InheritedSignatures\Case16;

trait T { function f() {} }
interface I { function f(int $a); }
class C implements I { use T; }

namespace InheritedSignatures\Case17;

trait T { abstract function f(int $a); }
class C { use T; function f(string $a) {} }

namespace InheritedSignatures\Case18;

trait T { abstract function f(int $a); }
trait U { function f(string $a) {} }
class C { use T, U; }

namespace InheritedSignatures\Case19;

trait T { abstract function f(int $a); }
trait U { function f(string $a) {} }
class C { use U, T; }

namespace InheritedSignatures\Case20;

trait T { abstract function f(int $a); }
trait U { abstract function f(string $a); }
abstract class C { use T, U; }

namespace InheritedSignatures\Case21;

trait T { abstract function f($a); }
trait U { abstract function f($a, $b = 0); }
class C { use T, U; function f($a) {} }

namespace InheritedSignatures\Case22;

trait T { abstract function f(int $a); }
class P { function f(string $a) {} }
class C extends P { use T; }

namespace InheritedSignatures\Case23;

trait T { abstract private function f(int $a); }
abstract class P { use T; }
class C extends P { private function f(int $a) {} }

namespace InheritedSignatures\Case24;

trait T { abstract protected function f(); }
class C { use T; private function f() {} }

namespace InheritedSignatures\Case25;

trait T { abstract static function f(); }
class C { use T; function f() {} }

namespace InheritedSignatures\Case26;

trait T { abstract function f(): int; }
class C { use T; function f(): string { return ''; } }

namespace InheritedSignatures\Case27;

interface I { function f(int $a); }
class P { function f($a) {} }
class C extends P implements I { function f(string $a) {} }

namespace InheritedSignatures\Case28;

interface I { function f(int $a); }
interface J { function f(string $a); }
class C implements I, J { function f(int $a) {} }

namespace InheritedSignatures\Case29;

interface I { function f(int $a); }
interface J { function f(string $a); }
class C implements I, J { function f(int|string $a) {} }

namespace InheritedSignatures\Case30;

interface I { function f(int $a); }
interface J { function f(string $a); }
abstract class C implements I, J {}

namespace InheritedSignatures\Case31;

interface I { function f(int $a); }
interface J { function f(string $a); }
interface K extends I, J {}

namespace InheritedSignatures\Case32;

interface I { function f(); }
interface J { static function f(); }
interface K extends I, J {}

namespace InheritedSignatures\Case33;

interface I { function f(int $a); }
class P { function f(string $a) {} }
class C extends P implements I {}

namespace InheritedSignatures\Case34;

interface I { function f(); }
class P { protected function f() {} }
class C extends P implements I {}

namespace InheritedSignatures\Case35;

interface I { function f(): int; }
class P { function f() {} }
class C extends P implements I {}

namespace InheritedSignatures\Case36;

interface I { function f(): int; }
class P { function f(): int { return 1; } }
class C extends P implements I { function f(): string { return ''; } }

namespace InheritedSignatures\Case37;

interface I { function f(); }
class P { function f(int $a) {} }
class C extends P implements I { function f(int $a = 1) {} }

namespace InheritedSignatures\Case38;

interface I { function __construct(int $a); }
class C implements I { function __construct() {} }

namespace InheritedSignatures\Case39;

interface I { function __construct($a); }
class C implements I { function __construct() {} }

namespace InheritedSignatures\Case40;

interface I { function __construct($a); }
class P implements I { function __construct($a) {} }
class C extends P { function __construct() {} }

namespace InheritedSignatures\Case41;

interface I { function __construct($a); }
class P { function __construct() {} }
class C extends P implements I {}

namespace InheritedSignatures\Case42;

class P { private final function __construct() {} }
class C extends P { function __construct() {} }

namespace InheritedSignatures\Case43;

class P { private function __construct() {} }
class C extends P { function __construct() {} }

namespace InheritedSignatures\Case44;

class P { final function __construct() {} }
class C extends P { function __construct() {} }

namespace InheritedSignatures\Case45;

trait T { private final function __construct() {} }
class P { use T; }
class C extends P { function __construct() {} }

namespace InheritedSignatures\Case46;

class P { private final function f() {} }
class C extends P { function f() {} }

namespace InheritedSignatures\Case47;

abstract class P { abstract function __construct(int $a); }
class C extends P { function __construct(string $a) {} }

namespace InheritedSignatures\Case48;

abstract class P { abstract function __construct(int $a); }
class C extends P { private function __construct(int $a) {} }

namespace InheritedSignatures\Case49;

class P { function __construct(int $a) {} }
class C extends P { private function __construct() {} }

namespace InheritedSignatures\Case50;

class P { static function f() {} }
class C extends P { static function f(int $a) {} }

namespace InheritedSignatures\Case51;

class P { private static function f() {} }
class C extends P { function f(int $a) {} }

namespace InheritedSignatures\Case52;

abstract class P { abstract protected function f(); }
class C extends P { private function f() {} }

namespace InheritedSignatures\Case53;

class P { function f(): static { return $this; } }
class C extends P { function f(): P { return $this; } }

namespace InheritedSignatures\Case54;

class P { function f(): static { return $this; } }
class C extends P { function f(): C { return $this; } }

namespace InheritedSignatures\Case55;

class P { function f(): static { return $this; } }
final class C extends P { function f(): C { return $this; } }

namespace InheritedSignatures\Case56;

class P { function f(): static { return $this; } }
class C extends P { function f(): self { return $this; } }

namespace InheritedSignatures\Case57;

class P { function f(): self { return $this; } }
class C extends P { function f(): static { return $this; } }

namespace InheritedSignatures\Case58;

class P { function &f() {} }
class C extends P { function f() {} }

namespace InheritedSignatures\Case59;

class P { function f(&$a) {} }
class C extends P { function f($a) {} }

namespace InheritedSignatures\Case60;

class P { function f() {} }
class C extends P { abstract function f(); }

namespace InheritedSignatures\Case61;

class P { function f() {} }
abstract class C extends P { abstract function f(); }

namespace InheritedSignatures\Case62;

class C { abstract static function f(); }

namespace InheritedSignatures\Case63;

class C extends \Exception { function getMessage(): string { return ''; } }

namespace InheritedSignatures\Case64;

class C extends \ArrayObject { function count(int $a): int { return 0; } }

namespace InheritedSignatures\Case65;

class C implements \Countable { function count() {} }

namespace InheritedSignatures\Case66;

class C implements \Countable { function count(): string { return ''; } }
