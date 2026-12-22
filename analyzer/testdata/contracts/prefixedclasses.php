<?php
namespace PrefixedUses;

use _PHPStan_abc\Foo;
class Child extends Foo {}
class ChildI implements \_PHPStan_abc\I {}
interface ChildII extends \_PHPStan_abc\I {}
class UseT { use \_PHPStan_abc\T; }
enum En implements \_PHPStan_abc\I { case A; }
function p1(Foo $a): void { echo 1; }
function p2(): Foo { return \PrefixedUses\any(); }
class M1 { public function m(Foo $a): void {} }
class M2 { public function m(): Foo { return \PrefixedUses\any(); } }
class M3 { public Foo $p; }
$c1 = function (Foo $a): void {};
$c2 = function (): Foo { return \PrefixedUses\any(); };
$c3 = fn (Foo $a): int => 1;
$n = new Foo();
$s = Foo::sm();
$k = Foo::C;
$sp = Foo::$sp;
$cl = Foo::class;
$io = \PrefixedUses\any() instanceof Foo;
try { \PrefixedUses\any(); } catch (Foo $e) { echo 1; }
#[Foo]
class Attr {}
/** @param Foo $a */
function d1($a): void { echo 1; }
/** @return Foo */
function d2() { return \PrefixedUses\any(); }
class D3 {
/** @var Foo */
public $p; }
/** @extends Foo<int> */
class D4 extends \ArrayObject {}
/** @mixin Foo */
class D5 {}
/** @method Foo m() */
class D6 {}
/** @property Foo $p */
class D7 {}
function d8(): void {
/** @var Foo $x */
$x = \PrefixedUses\any(); echo 1; }
/** @template T of Foo */
class D9 {}
/** @throws Foo */
function d10(): void { \PrefixedUses\any(); }
/** @phpstan-assert Foo $a */
function d11(mixed $a): void { \PrefixedUses\any(); }
$cc = Foo::sm(...);
function nn(?Foo $a, int|Foo $b): void { \PrefixedUses\any(); }
$an = new class extends Foo {};
$cn = new class { use \_PHPStan_abc\T; };
class Hk { public Foo $p { get => \PrefixedUses\any(); } }
/** @param array<int, Foo> $a */
function d12(array $a): void { \PrefixedUses\any(); }
class PC { public const Foo A = 1; }
/** @phpstan-type X Foo */
class D13 {}
/** @phpstan-import-type X from Foo */
class D14 {}
/** @phpstan-self-out Foo */
/** @phpstan-require-extends Foo */
interface D15 {}
/** @param-out Foo $a */
function d16(mixed &$a): void { \PrefixedUses\any(); }
$x1 = [Foo::class, 'sm'];
\PrefixedUses\any('_PHPStan_abc\Foo');

function any(mixed $value = null): mixed { return $value; }

class Unfound extends \RectorPrefix2024\Gone { use \PHPUnitPHAR\Gone; }

function unfound(\_PhpScoper1\Gone $a, \_HumbugBox2\Gone $b, \_phpstan_lower\Gone $c): void { \PrefixedUses\any([$a, $b, $c]); }

/** @mixin \RectorPrefix2024\Gone */
class UnfoundMixin {}
