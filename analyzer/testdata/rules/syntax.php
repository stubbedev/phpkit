<?php

namespace Syntax\argument_duplicate;

function g(int $a, int $b): void {} g(1, a: 1);

namespace Syntax\argument_nonUnpackAfterUnpacked;

function g(int ...$a): void {} g(...[1], 2);

namespace Syntax\argument_positionalAfterNamed;

function g(int $a, int $b): void {} g(a: 1, 2);

namespace Syntax\argument_unpackAfterNamed;

function g(int ...$a): void {} g(a: 1, ...[1]);

namespace Syntax\assert_trait;

trait T {}
/** @phpstan-assert T $a */ function f(mixed $a): void {}

namespace Syntax\assign_invalidExpr;

function f(): void { f() = 1; }

namespace Syntax\assign_this;

class A {
public function f(): void { $this = 1; } }

namespace Syntax\break_outOfLoop;

break;
function f(): void { continue; }

namespace Syntax\cast_unset;

function f(int $a): void {
echo (unset) $a; }

namespace Syntax\catch_notThrowable;

class A {} try {
echo 1; } catch (A $e) { }

namespace Syntax\class_nameInUse;

use Foo\A;
class A {}

namespace Syntax\class_noParent;

class A {
public function f(): void { parent::g();
echo parent::X;
new parent();
echo parent::$y; } }

namespace Syntax\classConstant_onTrait;

trait T {
const X = 1; }
echo T::X;

namespace Syntax\clone_nonObject;

function f(int $a): void { clone $a; }

namespace Syntax\closure_useSuperGlobal;

function f(): void { $x = function () use ($_GET) { }; }

namespace Syntax\closure_useThis;

class A {
public function f(): void { $a = 1; $x = function () use ($this) { }; } }

namespace Syntax\function_inner;

class A {
public function f(): void {
function g(): void {} } }

namespace Syntax\generics_trait;

trait T {}
/** @template T */ class A {}
/** @extends A<T2> */ class B extends A {}
trait T2 {}

namespace Syntax\global_this;

function f(): void { global $this; }

namespace Syntax\goto_labelUndefined;

function f(): void { goto a; }

namespace Syntax\instanceof_trait;

trait T {}
function f(object $o): bool { return $o instanceof T; }

namespace Syntax\label_unused;

function f(): void { a: echo 1; }

namespace Syntax\magicConstant_outOfClass;

echo __CLASS__;
function f(): void {
echo __CLASS__; }

namespace Syntax\magicConstant_outOfFunction;

echo __FUNCTION__;
echo __METHOD__;

namespace Syntax\magicConstant_outOfTrait;

echo __TRAIT__;
class A {
public function f(): void {
echo __TRAIT__; } }

namespace Syntax\methodTag_trait;

trait T {}
/** @method T f() */ class A {}

namespace Syntax\mixin_trait;

trait T {}
/** @mixin T */ class A {}

namespace Syntax\new_trait;

trait T {}
new T();

namespace Syntax\nullsafe_assign;

class A {
public ?A $a = null; }
function f(?A $a): void { $a?->a = null; }

namespace Syntax\nullsafe_byRef;

class A {
public ?A $a = null; }
function &f(?A $a) { return $a?->a; }
function g(?A $a): void { $b = &$a?->a; $c = fn &() => $a?->a; }

namespace Syntax\outOfClass_parent;

function f(): void { parent::g();
echo parent::X;
new parent();
echo parent::$y; }

namespace Syntax\outOfClass_self;

function f(): void { self::g();
echo self::X;
new self();
echo self::$y; }

namespace Syntax\outOfClass_static;

function f(): void { static::g();
echo static::X;
new static();
echo static::$y; }

namespace Syntax\parameter_requiredAfterOptional;

function f(int $a = 1, int $b): void {}

namespace Syntax\parameter_superglobal;

function f(int $_GET): void {}

namespace Syntax\parameter_this;

function f(int $this): void {}
class A {
public function f(int $this): void {} }

namespace Syntax\parameter_trait;

trait T {}
function f(T $a): void {}

namespace Syntax\property_staticAccess;

class A {
public int $a = 1; }
function f(): int { return A::$a; }

namespace Syntax\property_trait;

trait T {}
class A {
public T $a; }

namespace Syntax\propertyTag_trait;

trait T {}
/** @property T $a */ class A {}

namespace Syntax\return_trait;

trait T {}
function f(): T { throw new \Exception(); }

namespace Syntax\selfOut_trait;

trait T {}
class A {
/** @phpstan-self-out T */ public function f(): void {} }

namespace Syntax\static_this;

function f(): void { static $this; }

namespace Syntax\staticClassAccess_privateConstant;

class A {
private const X = 1;
public function f(): int { return static::X; } }

namespace Syntax\staticClassAccess_privateMethod;

class A {
private static function x(): int { return 1; }
public function f(): int { return static::x(); } }

namespace Syntax\staticClassAccess_privateProperty;

class A {
private static int $x = 1;
public function f(): int { return static::$x; } }

namespace Syntax\staticProperty_nonStaticAccess;

class A {
public static int $a = 1; }
function f(A $a): int { return $a->a; }

namespace Syntax\typeAlias_trait;

trait T {}
/** @phpstan-type X T */ class A {}

namespace Syntax\unset_hookedProperty;

class A {
public int $a { get => 1; } }
function f(A $a): void { unset($a->a); }

namespace Syntax\unset_possiblyHookedProperty;

class A {
public int $a = 1; }
function f(A $a): void { unset($a->a); }

namespace Syntax\unset_readOnlyProperty;

class A {
public function __construct(public readonly int $a) {} }
function f(A $a): void { unset($a->a); }

namespace Syntax\unset_readOnlyPropertyByPhpDoc;

class A {
/** @readonly */ public int $a = 1; }
function f(A $a): void { unset($a->a); }

namespace Syntax\unset_variable;

function f(): void { unset($a); }

namespace Syntax\use_nameInUse;

use Foo\A;
class A {}

namespace Syntax\varTag_trait;

trait T {}
function f(): void {
/** @var T $a */ $a = g(); }
function g(): mixed { return 1; }
