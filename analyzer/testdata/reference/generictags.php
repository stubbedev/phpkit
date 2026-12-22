<?php
namespace GenericTags;
class Plain {}
/** @template T */ class One { /** @var T */ public $t; }
/**
 * @template A
 * @template B of int
 */
class Two { /** @var A */ public $a; /** @var B */ public $b; }
/** @template T */ interface IOne { /** @return T */ function t(); }
/** @template T of Plain<int> */ class C1a { /** @var T */ public $t; }
/** @template T = Plain<int> */ class C1b { /** @var T */ public $t; }
/** @mixin Plain<int> */ class C1c {}
/** @phpstan-type Al Plain<int> */ class C1d {}
class C1e { /** @phpstan-assert Plain<int> $x */ function f(mixed $x): void {} }
class C1f { /** @phpstan-self-out Plain<int> */ function f(): void {} }
class C1g { /** @param-out Plain<int> $x */ function f(mixed &$x): void {} }
class C1h { /** @param-closure-this Plain<int> $x */ function f(callable $x): void {} }
class C1i { /** @throws Plain<int> */ function f(callable $x): void {} }
/** @method Plain<int> foo() */ class C1j {}
/** @method int foo(Plain<int> $a) */ class C1k {}
/** @property Plain<int> $foo */ class C1l {}
class C1m { /** @var Plain<int> */ const X = 1; }
class C1n { /** @var Plain<int> */ public $x; }
class C1o { /** @template T of Plain<int>
 * @param T $x */ function f($x): void {} }
/** @template T of Plain<int>
 * @param T $x */ function fo1($x): void {}
/** @phpstan-assert Plain<int> $x */ function fp1(mixed $x): void {}
/** @param-out Plain<int> $x */ function fq1(mixed &$x): void {}
/** @param-closure-this Plain<int> $x */ function fr1(callable $x): void {}
/** @return Plain<int> */ function fs1() { throw new \Exception; }
/** @param Plain<int> $x */ function ft1($x): void {}
function fu1(mixed $m): void { /** @var Plain<int> $x */
 $x = $m; echo 1; }
/** @phpstan-require-extends Plain<int> */ interface C1p {}
/** @implements Plain<int> */ class C1q {}
/** @use Plain<int> */ class C1r {}
class C1s { /** @phpstan-assert-if-true Plain<int> $this->p */ function f(): bool { return true; } public mixed $p = 1; }
interface C1t { /** @phpstan-assert Plain<int> $x */ function f(mixed $x): void; }
trait C1u { /** @var Plain<int> */ public $q; /** @param-out Plain<int> $x */ function f(mixed &$x): void {} }
class C1v { use C1u; }
/** @template T of One<int, int> */ class C2a { /** @var T */ public $t; }
/** @template T = One<int, int> */ class C2b { /** @var T */ public $t; }
/** @mixin One<int, int> */ class C2c {}
/** @phpstan-type Al One<int, int> */ class C2d {}
class C2e { /** @phpstan-assert One<int, int> $x */ function f(mixed $x): void {} }
class C2f { /** @phpstan-self-out One<int, int> */ function f(): void {} }
class C2g { /** @param-out One<int, int> $x */ function f(mixed &$x): void {} }
class C2h { /** @param-closure-this One<int, int> $x */ function f(callable $x): void {} }
class C2i { /** @throws One<int, int> */ function f(callable $x): void {} }
/** @method One<int, int> foo() */ class C2j {}
/** @method int foo(One<int, int> $a) */ class C2k {}
/** @property One<int, int> $foo */ class C2l {}
class C2m { /** @var One<int, int> */ const X = 1; }
class C2n { /** @var One<int, int> */ public $x; }
class C2o { /** @template T of One<int, int>
 * @param T $x */ function f($x): void {} }
/** @template T of One<int, int>
 * @param T $x */ function fo2($x): void {}
/** @phpstan-assert One<int, int> $x */ function fp2(mixed $x): void {}
/** @param-out One<int, int> $x */ function fq2(mixed &$x): void {}
/** @param-closure-this One<int, int> $x */ function fr2(callable $x): void {}
/** @return One<int, int> */ function fs2() { throw new \Exception; }
/** @param One<int, int> $x */ function ft2($x): void {}
function fu2(mixed $m): void { /** @var One<int, int> $x */
 $x = $m; echo 1; }
/** @phpstan-require-extends One<int, int> */ interface C2p {}
/** @implements One<int, int> */ class C2q {}
/** @use One<int, int> */ class C2r {}
class C2s { /** @phpstan-assert-if-true One<int, int> $this->p */ function f(): bool { return true; } public mixed $p = 1; }
interface C2t { /** @phpstan-assert One<int, int> $x */ function f(mixed $x): void; }
trait C2u { /** @var One<int, int> */ public $q; /** @param-out One<int, int> $x */ function f(mixed &$x): void {} }
class C2v { use C2u; }
/** @template T of Two<int> */ class C3a { /** @var T */ public $t; }
/** @template T = Two<int> */ class C3b { /** @var T */ public $t; }
/** @mixin Two<int> */ class C3c {}
/** @phpstan-type Al Two<int> */ class C3d {}
class C3e { /** @phpstan-assert Two<int> $x */ function f(mixed $x): void {} }
class C3f { /** @phpstan-self-out Two<int> */ function f(): void {} }
class C3g { /** @param-out Two<int> $x */ function f(mixed &$x): void {} }
class C3h { /** @param-closure-this Two<int> $x */ function f(callable $x): void {} }
class C3i { /** @throws Two<int> */ function f(callable $x): void {} }
/** @method Two<int> foo() */ class C3j {}
/** @method int foo(Two<int> $a) */ class C3k {}
/** @property Two<int> $foo */ class C3l {}
class C3m { /** @var Two<int> */ const X = 1; }
class C3n { /** @var Two<int> */ public $x; }
class C3o { /** @template T of Two<int>
 * @param T $x */ function f($x): void {} }
/** @template T of Two<int>
 * @param T $x */ function fo3($x): void {}
/** @phpstan-assert Two<int> $x */ function fp3(mixed $x): void {}
/** @param-out Two<int> $x */ function fq3(mixed &$x): void {}
/** @param-closure-this Two<int> $x */ function fr3(callable $x): void {}
/** @return Two<int> */ function fs3() { throw new \Exception; }
/** @param Two<int> $x */ function ft3($x): void {}
function fu3(mixed $m): void { /** @var Two<int> $x */
 $x = $m; echo 1; }
/** @phpstan-require-extends Two<int> */ interface C3p {}
/** @implements Two<int> */ class C3q {}
/** @use Two<int> */ class C3r {}
class C3s { /** @phpstan-assert-if-true Two<int> $this->p */ function f(): bool { return true; } public mixed $p = 1; }
interface C3t { /** @phpstan-assert Two<int> $x */ function f(mixed $x): void; }
trait C3u { /** @var Two<int> */ public $q; /** @param-out Two<int> $x */ function f(mixed &$x): void {} }
class C3v { use C3u; }
/** @template T of Two<int, string> */ class C4a { /** @var T */ public $t; }
/** @template T = Two<int, string> */ class C4b { /** @var T */ public $t; }
/** @mixin Two<int, string> */ class C4c {}
/** @phpstan-type Al Two<int, string> */ class C4d {}
class C4e { /** @phpstan-assert Two<int, string> $x */ function f(mixed $x): void {} }
class C4f { /** @phpstan-self-out Two<int, string> */ function f(): void {} }
class C4g { /** @param-out Two<int, string> $x */ function f(mixed &$x): void {} }
class C4h { /** @param-closure-this Two<int, string> $x */ function f(callable $x): void {} }
class C4i { /** @throws Two<int, string> */ function f(callable $x): void {} }
/** @method Two<int, string> foo() */ class C4j {}
/** @method int foo(Two<int, string> $a) */ class C4k {}
/** @property Two<int, string> $foo */ class C4l {}
class C4m { /** @var Two<int, string> */ const X = 1; }
class C4n { /** @var Two<int, string> */ public $x; }
class C4o { /** @template T of Two<int, string>
 * @param T $x */ function f($x): void {} }
/** @template T of Two<int, string>
 * @param T $x */ function fo4($x): void {}
/** @phpstan-assert Two<int, string> $x */ function fp4(mixed $x): void {}
/** @param-out Two<int, string> $x */ function fq4(mixed &$x): void {}
/** @param-closure-this Two<int, string> $x */ function fr4(callable $x): void {}
/** @return Two<int, string> */ function fs4() { throw new \Exception; }
/** @param Two<int, string> $x */ function ft4($x): void {}
function fu4(mixed $m): void { /** @var Two<int, string> $x */
 $x = $m; echo 1; }
/** @phpstan-require-extends Two<int, string> */ interface C4p {}
/** @implements Two<int, string> */ class C4q {}
/** @use Two<int, string> */ class C4r {}
class C4s { /** @phpstan-assert-if-true Two<int, string> $this->p */ function f(): bool { return true; } public mixed $p = 1; }
interface C4t { /** @phpstan-assert Two<int, string> $x */ function f(mixed $x): void; }
trait C4u { /** @var Two<int, string> */ public $q; /** @param-out Two<int, string> $x */ function f(mixed &$x): void {} }
class C4v { use C4u; }
/** @template T of One */ class C5a { /** @var T */ public $t; }
/** @template T = One */ class C5b { /** @var T */ public $t; }
/** @mixin One */ class C5c {}
/** @phpstan-type Al One */ class C5d {}
class C5e { /** @phpstan-assert One $x */ function f(mixed $x): void {} }
class C5f { /** @phpstan-self-out One */ function f(): void {} }
class C5g { /** @param-out One $x */ function f(mixed &$x): void {} }
class C5h { /** @param-closure-this One $x */ function f(callable $x): void {} }
class C5i { /** @throws One */ function f(callable $x): void {} }
/** @method One foo() */ class C5j {}
/** @method int foo(One $a) */ class C5k {}
/** @property One $foo */ class C5l {}
class C5m { /** @var One */ const X = 1; }
class C5n { /** @var One */ public $x; }
class C5o { /** @template T of One
 * @param T $x */ function f($x): void {} }
/** @template T of One
 * @param T $x */ function fo5($x): void {}
/** @phpstan-assert One $x */ function fp5(mixed $x): void {}
/** @param-out One $x */ function fq5(mixed &$x): void {}
/** @param-closure-this One $x */ function fr5(callable $x): void {}
/** @return One */ function fs5() { throw new \Exception; }
/** @param One $x */ function ft5($x): void {}
function fu5(mixed $m): void { /** @var One $x */
 $x = $m; echo 1; }
/** @phpstan-require-extends One */ interface C5p {}
/** @implements One */ class C5q {}
/** @use One */ class C5r {}
class C5s { /** @phpstan-assert-if-true One $this->p */ function f(): bool { return true; } public mixed $p = 1; }
interface C5t { /** @phpstan-assert One $x */ function f(mixed $x): void; }
trait C5u { /** @var One */ public $q; /** @param-out One $x */ function f(mixed &$x): void {} }
class C5v { use C5u; }
/** @template T of array<One> */ class C6a { /** @var T */ public $t; }
/** @template T = array<One> */ class C6b { /** @var T */ public $t; }
/** @phpstan-type Al array<One> */ class C6d {}
class C6e { /** @phpstan-assert array<One> $x */ function f(mixed $x): void {} }
class C6f { /** @phpstan-self-out array<One> */ function f(): void {} }
class C6g { /** @param-out array<One> $x */ function f(mixed &$x): void {} }
class C6i { /** @throws array<One> */ function f(callable $x): void {} }
/** @method array<One> foo() */ class C6j {}
/** @method int foo(array<One> $a) */ class C6k {}
/** @property array<One> $foo */ class C6l {}
class C6m { /** @var array<One> */ const X = 1; }
class C6n { /** @var array<One> */ public $x; }
class C6o { /** @template T of array<One>
 * @param T $x */ function f($x): void {} }
/** @template T of array<One>
 * @param T $x */ function fo6($x): void {}
/** @phpstan-assert array<One> $x */ function fp6(mixed $x): void {}
/** @param-out array<One> $x */ function fq6(mixed &$x): void {}
/** @return array<One> */ function fs6() { throw new \Exception; }
/** @param array<One> $x */ function ft6($x): void {}
function fu6(mixed $m): void { /** @var array<One> $x */
 $x = $m; echo 1; }
class C6s { /** @phpstan-assert-if-true array<One> $this->p */ function f(): bool { return true; } public mixed $p = 1; }
interface C6t { /** @phpstan-assert array<One> $x */ function f(mixed $x): void; }
trait C6u { /** @var array<One> */ public $q; /** @param-out array<One> $x */ function f(mixed &$x): void {} }
class C6v { use C6u; }
class Pl {} interface PI {} /** @template T */ interface GI {} /** @template T */ class G {}
/** @implements PI<int> */ class A1 {}
/** @implements PI<int> */ class A2 implements GI {}
/** @implements PI<int> */ class A3 implements PI {}
/** @extends Pl<int> */ class A4 {}
/** @extends Pl<int> */ class A5 extends G {}
/** @extends Pl<int> */ class A6 extends Pl {}
/** @implements GI<int> */ class A7 {}
/** @implements GI<int> */ class A8 implements PI {}
/** @extends G<int> */ class A9 {}
/** @extends G<int> */ class B1 extends Pl {}
/** @extends PI<int> */ interface B2 {}
/** @extends PI<int> */ interface B3 extends GI {}
/** @implements PI<int> */ interface B4 {}
/** @extends GI<int> */ interface B5 {}
/** @implements GI<int> */ enum B6 {}
/** @implements PI<int> */ enum B7 {}
/** @implements Nope<int> */ class B8 {}
