<?php

namespace ClassMembers\Case1;

function f($x) { static $x; }

namespace ClassMembers\Case2;

function f() { static $x; static $x; }

namespace ClassMembers\Case3;

$f = function () use ($_GET) {};

namespace ClassMembers\Case4;

class One {}
class_alias('One', 'int');

namespace ClassMembers\Case5;

class One {}
class_alias('N\One', 'N\self');

namespace ClassMembers\Case6;

class One {}
class_alias('N\One', 'N\Uno'); class_alias('N\One', 'N\Uno');

namespace ClassMembers\Case7;

class One {}
class_alias('N\One', 'N\Two');

namespace ClassMembers\Case8;

#[\AllowDynamicProperties] trait T {}

namespace ClassMembers\Case9;

#[\AllowDynamicProperties] interface T {}

namespace ClassMembers\Case10;

#[\AllowDynamicProperties] enum T {}

namespace ClassMembers\Case11;

#[\AllowDynamicProperties] readonly class T {}

namespace ClassMembers\Case12;

#[\AllowDynamicProperties] class T {}

namespace ClassMembers\Case13;

#[\Attribute] trait T {}

namespace ClassMembers\Case14;

#[\Attribute] interface T {}

namespace ClassMembers\Case15;

#[\Attribute] enum T {}

namespace ClassMembers\Case16;

#[\Attribute] abstract class T {}

namespace ClassMembers\Case17;

class C { #[\NoDiscard] function __clone() {} }

namespace ClassMembers\Case18;

class C { #[\NoDiscard] function __construct() {} }

namespace ClassMembers\Case19;

class C { #[\NoDiscard] function f(): void {} }

namespace ClassMembers\Case20;

class C { #[\NoDiscard] function f(): never { exit; } }

namespace ClassMembers\Case21;

class C { #[\NoDiscard] function f() {} }

namespace ClassMembers\Case22;

class C { public int $a { #[\NoDiscard] get => 1; } }

namespace ClassMembers\Case23;

#[\NoDiscard] function f(): void {}

namespace ClassMembers\Case24;

class C { public private(set) int $a { get => 1; } }

namespace ClassMembers\Case25;

class C { public private(set) int $a { get => $this->a; } }

namespace ClassMembers\Case26;

class C { public private(set) int $a { set { } } }

namespace ClassMembers\Case27;

class C { public private(set) int $a { set => 1; } }

namespace ClassMembers\Case28;

class C { public public(set) int $a { get => 1; } }

namespace ClassMembers\Case29;

abstract class C { public private(set) abstract int $a { get; } }

namespace ClassMembers\Case30;

abstract class C { public protected(set) abstract int $a { get; } }

namespace ClassMembers\Case31;

interface C { public protected(set) int $a { get; } }

namespace ClassMembers\Case32;

class C { function f() { $x = parent::$a::get(); } }

namespace ClassMembers\Case33;

class P { public $a; }
class C extends P { public $a { get { return parent::$b::get(); } } }

namespace ClassMembers\Case34;

class P { public $a; }
class C extends P { public $a { get { return parent::$a::set(1); } } }

namespace ClassMembers\Case35;

class P { public $a; }
class C extends P { public $a { get { return parent::$a::get(); } } }

namespace ClassMembers\Case36;

class P { public $a; }
class C extends P { public $a { get { return parent::$a::get(1); } } }

namespace ClassMembers\Case37;

interface I { public string $p { set(int|string $v); } }
class C implements I { public string $p; }

namespace ClassMembers\Case38;

interface I { public string $p { get; } }
class C implements I { public string $p; }

namespace ClassMembers\Case39;

interface I { public $p { &get; } }
class C implements I { public $p { get => 1; } }

namespace ClassMembers\Case40;

interface I { public $p { &get; } }
class C implements I { public $p; }

namespace ClassMembers\Case41;

interface I { public $p { get; } }
class C implements I { public $p { &get { $x = 1; return $x; } } }

namespace ClassMembers\Case42;

class C { public string $p { set(int $v) {} } }

namespace ClassMembers\Case43;

class C { public string $p { set(int|string $v) {} } }

namespace ClassMembers\Case44;

class C { public string $p { set($v) {} } }

namespace ClassMembers\Case45;

class C { public $p { set(string $v) {} } }

namespace ClassMembers\Case46;

class A { public string $p { set(int|string $v) {} } }
class B extends A { public string $p { set(string $v) {} } }

namespace ClassMembers\Case47;

class A { public int|string $p; }
class B extends A { public int|string $p { set(int $v) {} } }

namespace ClassMembers\Case48;

class C { function __debugInfo() { return 1; } } var_dump(new C);

namespace ClassMembers\Case49;

class C { function f() { return function () { static $a; static $a; }; } }

namespace ClassMembers\Case50;

interface I { function f(); }
abstract class P { abstract static function f(); }
class C extends P implements I { static function f() {} }

namespace ClassMembers\Case51;

class C { const X = self::X; } echo C::X;

namespace ClassMembers\Case52;

class A { public $x; }
class B extends A { protected $x; }

namespace ClassMembers\Case53;

class C { public $a; public $a; }

namespace ClassMembers\Case54;

class C { function f() {} function F() {} }

namespace ClassMembers\Case55;

class C { const A = 1, A = 2; }

namespace ClassMembers\Case56;

enum E { case A; case A; }

namespace ClassMembers\Case57;

enum E: int { case A = 1; case B = 1; }

namespace ClassMembers\Case58;

enum E: int { case A; }

namespace ClassMembers\Case59;

enum E { case A = 1; }

namespace ClassMembers\Case60;

enum E: float { case A = 1.0; }

namespace ClassMembers\Case61;

class P { public $a; }
class C extends P { public $a { get => 1; } } $c = new C; $c->a = 2; echo $c->a;

namespace ClassMembers\Case62;

class P { public $a; }
class C extends P { public $a { set { } } } $c = new C; $c->a = 2; echo $c->a;

namespace ClassMembers\Case63;

class P { public int $a = 1; }
class C extends P { public int $a { get => 1; } } $c = new C; $c->a = 2;

namespace ClassMembers\Case64;

class P { public $a { get => 1; } }
class C extends P { public $a { get => 2; } } $c = new C; $c->a = 2;

namespace ClassMembers\Case65;

abstract class P { abstract public $a { get; } }
class C extends P { public $a { get => 2; } } $c = new C; $c->a = 2;

namespace ClassMembers\Case66;

class P { public $a { get => 1; } }
class C extends P { public $a; } $c = new C; $c->a = 2;

namespace ClassMembers\Case67;

class P { public $a { get => 1; } }
class C extends P { public $a { set {} } } $c = new C; $c->a = 2; echo $c->a;

namespace ClassMembers\Case68;

class P { private $a; }
class C extends P { public $a { get => 1; } } $c = new C; $c->a = 2;

namespace ClassMembers\Case69;

class G { public $a; }
class P extends G { public $a { get => 1; } }
class C extends P { public $a { get => 1; } } $c = new C; $c->a = 2;

namespace ClassMembers\Case70;

class C { public $a { get => 1; } } $c = new C; $c->a = 2;

namespace ClassMembers\Case71;

class P { public $a; }
class C extends P { public private(set) $a { get => 1; } }

namespace ClassMembers\Case72;

class C { public private(set) $a { &get { return $this->b; } } private $b; }

namespace ClassMembers\Case73;

class P { public string $p { set(int|string $v) {} } }
class C extends P { public string $p; }

namespace ClassMembers\Case74;

class P { public string $p { set(int|string $v) {} } }
class C extends P { public string $p { get => 'a'; } }

namespace ClassMembers\Case75;

class P { public string $p { set(int|string $v) {} } }
class C extends P { public string $p { set => 'a'; } }

namespace ClassMembers\Case76;

class P { public string $p { set(int|string $v) {} } }
class C extends P { public string $p { set { } } }

namespace ClassMembers\Case77;

class P { public string $p { set(int|string $v) {} } }
class C extends P { public string $p { set(int|string|null $v) {} } }

namespace ClassMembers\Case78;

abstract class P { abstract public string $p { set(int|string $v); } }
class C extends P { public string $p; }

namespace ClassMembers\Case79;

class P { public $p { &get { static $x; return $x; } } }
class C extends P { public $p { get => 1; } }

namespace ClassMembers\Case80;

class P { public $p { get => 1; } }
class C extends P { public $p { &get { static $x; return $x; } } }

namespace ClassMembers\Case81;

interface I { public int|string $p { get; } }
class C implements I { public int $p; }

namespace ClassMembers\Case82;

interface I { public int $p { set; } }
class C implements I { public int|string $p; }

namespace ClassMembers\Case83;

interface I { public int $p { get; set; } }
class C implements I { public int|string $p; }

namespace ClassMembers\Case84;

class C { public int $a { get { return 1; } final set { } } }

namespace ClassMembers\Case85;

class C { function __debugInfo() { return null; } } var_dump(new C);

namespace ClassMembers\Case86;

class C { function __toString() { return 1; } } echo new C;

namespace ClassMembers\Case87;

class C { function __toString() { return []; } } echo new C;

namespace ClassMembers\Case88;

class C { function __serialize() { return 1; } } serialize(new C);

namespace ClassMembers\Case89;

class C { function __sleep() { return 1; } } serialize(new C);

namespace ClassMembers\Case90;

class C { function __isset($n) { return []; } } isset((new C)->a);

namespace ClassMembers\Case91;

class C { function __set_state($n) { } }

namespace ClassMembers\Case92;

class C { function __get() { } }

namespace ClassMembers\Case93;

class C { function __call($a) { } }

namespace ClassMembers\Case94;

class C { static function __call($a, $b) { } }

namespace ClassMembers\Case95;

class C { function __callStatic($a, $b) { } }

namespace ClassMembers\Case96;

class C { function __set($a) { } }

namespace ClassMembers\Case97;

class C { function __clone($a) { } }

namespace ClassMembers\Case98;

class C { function __get(&$a) { } }

namespace ClassMembers\Case99;

class C { function __isset($a): int { } }

namespace ClassMembers\Case100;

class C { function __invoke(...$a) { } }

namespace ClassMembers\Case101;

class C { function __destruct($a) { } }

namespace ClassMembers\Case102;

class C { function __construct(): void { } }

namespace ClassMembers\Case103;

class C { function __get(int $a) { } }

namespace ClassMembers\Case104;

class C { private function __get($a) { } }

namespace ClassMembers\Case105;

trait T { public function foo(): self&\Iterator {} }

namespace ClassMembers\Case106;

trait T { public function foo(): parent&\Iterator {} }

namespace ClassMembers\Case107;

trait T { public function foo(): static&\Iterator {} }

namespace ClassMembers\Case108;

trait T { public self&\Iterator $a; }

namespace ClassMembers\Case109;

class C { public function foo(): self&\Iterator { return $this; } }

namespace ClassMembers\Case110;

class P {}
class C extends P { public function foo(): parent&\Iterator { throw new \Exception; } }

namespace ClassMembers\Case111;

interface I { public function foo(): self&\Iterator; }

namespace ClassMembers\Case112;

enum E { public function foo(): self&\Iterator { throw new \Exception; } }

namespace ClassMembers\Case113;

trait T { public function foo(): (self&\Iterator)|null {} }

namespace ClassMembers\Case114;

class C { public $a { get => 1; } function f() { return parent::$a::get(); } }

namespace ClassMembers\Case115;

class P { public $a; public $b; }
class C extends P { public $a { get => parent::$b::get(); } }

namespace ClassMembers\Case116;

class P { public $a; }
class C extends P { public $a { get => parent::$a::set(1); } }

namespace ClassMembers\Case117;

class P { public $a; }
class C extends P { public $a { get => parent::$a::foo(); } }

namespace ClassMembers\Case118;

class C { public $a { get => parent::$a::get(); } }

namespace ClassMembers\Case119;

class One {}
class P { public $a; }
class C extends P { public $a { get => One::$a::get(); } }

namespace ClassMembers\Case120;

class A { public $p { set {} } }
class B extends A { public $p { #[\Override] get => 1; } }

namespace ClassMembers\Case121;

class A { public $p { set {} } }
class B extends A { public $p { #[\Override] set {} } }

namespace ClassMembers\Case122;

class A { public $p; }
class B extends A { public $p { #[\Override] get => 1; } }

namespace ClassMembers\Case123;

interface I { public $p { get; } }
class B implements I { public $p { #[\Override] get => 1; } }

namespace ClassMembers\Case124;

interface I { public $p { get; } }
class B implements I { public $p { get => 1; #[\Override] set {} } }

namespace ClassMembers\Case125;

class A { private $p { get => 1; } }
class B extends A { public $p { #[\Override] get => 1; } }

namespace ClassMembers\Case126;

class P { public $a; }
class C extends P { public $a { get { $f = fn() => parent::$a::get(); return $f(); } } }

namespace ClassMembers\Case127;

class P { public $a; }
class C extends P { public $a { get { return new class { public $b { get => parent::$b::get(); } }; } } }

namespace ClassMembers\Case128;

class P { public $a; }
class C extends P { function __construct(public $a { get => parent::$a::get(); }) {} }

namespace ClassMembers\Case129;

class P { static $a = 'N\P'; static function get() { return 1; } }
class C extends P { function f() { return parent::$a::get(); } }

namespace ClassMembers\Case130;

class P { static $a = 'N\P'; static function go() { return 1; } }
class C extends P { function f() { return parent::$a::go(); } }

namespace ClassMembers\Case131;

trait T { const A = 1; }
trait U { use T; const A = 2; }

namespace ClassMembers\Case132;

trait T { const A = 1; }
enum E { use T; case A; }

namespace ClassMembers\Case133;

trait T { const A = 1; }
enum E { use T; const A = 1; }

namespace ClassMembers\Case134;

class C { const ?Nope A = null; }

namespace ClassMembers\Case135;

#[AllowDynamicProperties] trait T {}

namespace ClassMembers\Case136;

trait T { function f() { return new class { public self&\Iterator $a; }; } }

namespace ClassMembers\Case137;

class P { public $a; }
class C extends P { public $a { get => parent::$a::get(); } }

namespace ClassMembers\Case138;

class P { public $a; }
class C extends P { function __construct(public $a { get { return parent::$a::get(); } }) {} }

namespace ClassMembers\Case139;

class P { public $a; }
class C extends P { public private(set) int $a { get => 1; } }

namespace ClassMembers\Case140;

class C { public readonly int $a { get => 1; } }

namespace ClassMembers\Case141;

class C { function __debugInfo(): ?array { return []; } }

namespace ClassMembers\Case142;

class C { function __debugInfo(): array { return []; } }

namespace ClassMembers\Case143;

class P { public int $a = 1; }
class C extends P { public int $a { get => parent::$a::get() + 1; } }

namespace ClassMembers\Case144;

class P { public int $a = 1; }
class C extends P { public int $a { set { parent::$a::set($value); } } }

namespace ClassMembers\Case145;

class One {}
class P { public $a = 'N\One'; }
class C extends P { public $a { get => parent::$a::nope(); } }
