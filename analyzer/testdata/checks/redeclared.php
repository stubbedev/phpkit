<?php

namespace Redeclared\Case1;

class C { function __call($a, $b) {} } (new C)->{'a'}();

namespace Redeclared\Case2;

if (true) { function A() {} function A() {} }

namespace Redeclared\Case3;

if (true) { class A {}
class A {} }

namespace Redeclared\Case4;

if (true) { class A {} function A() {} }

namespace Redeclared\Case5;

function q() { function A() {} function a() {} } q();

namespace Redeclared\Case6;

$a = 1; $r = &abs($a);

namespace Redeclared\Case7;

$r = &strlen('x');

namespace Redeclared\Case8;

function f() { return 1; } $r = &f();

namespace Redeclared\Case9;

function &g() { static $x; return $x; } $r = &g();

namespace Redeclared\Case10;

class C { function m() { return 1; } } $r = &(new C)->m();

namespace Redeclared\Case11;

class C { static function m() { return 1; } } $r = &C::m();

namespace Redeclared\Case12;

class C { public array $a = []; function &m() { return $this->a; } } $r = &(new C)->m();

namespace Redeclared\Case13;

function assert() {}

namespace Redeclared\Case14;

if (1) { function assert() {} }

namespace Redeclared\Case15;

class C { function assert() {} }

namespace Redeclared\Case16;

function strlen() {}

namespace Redeclared\Case17;

class stdClass {}

namespace Redeclared\Case18;

trait T { abstract private function m(int $a); }
abstract class C { use T; }

namespace Redeclared\Case19;

trait T { abstract private function m(int $a); }
abstract class C { use T; private function m(int $a) {} }

namespace Redeclared\Case20;

trait T { abstract private function m(int $a); }
abstract class C { use T; }
class D extends C { function m(int $a) {} }

namespace Redeclared\Case21;

trait T { abstract protected function m(int $a); }
abstract class C { use T; }

namespace Redeclared\Case22;

trait T { abstract private function m(int $a); }
abstract class C { use T; }
abstract class D extends C { }

namespace Redeclared\Case23;

function __autoload() {}
class C { function __autoload() {} }
