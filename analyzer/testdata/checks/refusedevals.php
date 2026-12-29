<?php
namespace RefusedEvals;
class Near { public function duplicate(): static { return $this; } final public function last(): void {} }
function e0(): void { eval('fn(): void => 1;'); }
function e1(): void { eval('fn(): never => 1;'); }
function e2(): void { eval('function f(): void { return 1; }'); }
function e3(): void { eval('function f(): void { return null; }'); }
function e4(): void { eval('function f(): never { return; }'); }
function e5(): void { eval('function f(): int { return; }'); }
function e6(): void { eval('$a[];'); }
function e7(): void { eval('f($a[]);'); }
function e8(): void { eval('echo $a[];'); }
function e9(): void { eval('$b = $a[];'); }
function e10(): void { eval('$b = &$a[];'); }
function e11(): void { eval('$a[][] = 1;'); }
function e12(): void { eval('$a[]->x;'); }
function e13(): void { eval('return $a[];'); }
function e14(): void { eval('[$a[]] = [1];'); }
function e15(): void { eval('foreach ([1] as $a[]) {}'); }
function e16(): void { eval('$a[] ?? 1;'); }
function e17(): void { eval('isset($a[]);'); }
function e18(): void { eval('$a[] .= 1;'); }
function e19(): void { eval('class TC { public int $x = "a"; }'); }
function e20(): void { eval('class TD { public int $x = FOO; }'); }
function e21(): void { eval('class TE { public float $x = 1; }'); }
function e22(): void { eval('class TF { public int $x = null; }'); }
function e23(): void { eval('class TG { public int $x = 1 + 1.5; }'); }
function e24(): void { eval('class TH { public int $x = "a" . "b"; }'); }
function e25(): void { eval('function g(int $x = "a") {}'); }
function e26(): void { eval('function h(int $x = FOO) {}'); }
function e27(): void { eval('function strlen($x) {}'); }
function e28(): void { eval('namespace N; function strlen($x) {}'); }
function e29(): void { eval('echo self::X;'); }
function e30(): void { eval('function i() { return self::X; }'); }
function e31(): void { eval('$f = function () { return self::X; };'); }
function e32(): void { eval('goto a;'); }
function e33(): void { eval('while (1) { goto b; } b:'); }
function e34(): void { eval('#[Attribute] function j() {}'); }
function e35(): void { eval('abstract class K { abstract function m() {} }'); }
function e36(): void { eval('class L { function __get() {} }'); }
function e37(): void { eval('class M { static function __construct() {} }'); }
function e38(): void { eval('interface O { private function x(); }'); }
function e39(): void { eval('class V { const int X = "a"; }'); }
function e40(): void { eval('class W { function __toString(): int { return 1; } }'); }
function e41(): void { eval('enum E1: int { case A = "a"; }'); }
function e42(): void { eval('use Foo\\Bar; class Bar {}'); }
function e43(): void { eval('function k($x, $x) {}'); }
function e44(): void { eval('static fn() => $this;'); }
function e45(): void { eval('class PX { function __invoke(): static { return 1; } }'); }
function e46(): void { eval('declare(strict_types=1); echo 1;'); }
function e47(): void { eval('echo 1; declare(strict_types=1);'); }
function e48(): void { eval('namespace A; echo 1;'); }
function e49(): void { eval('echo 1; namespace A;'); }
function e50(): void { eval('$this = 1;'); }
function e51(): void { eval('function l(callable $c = "x") {}'); }
function e52(): void { eval('function p(): void { yield 1; }'); }
function e53(): void { eval('function q(): int { yield 1; }'); }
function e54(): void { eval('class S1 { abstract function a(); }'); }
function e55(): void { eval('class S2 { public $a; public $a; }'); }
function e56(): void { eval('new class { final private function z() {} };'); }
function e57(): void { eval('final abstract class S3 {}'); }
function e58(): void { eval('readonly class S4 { public $a; }'); }
function e59(): void { eval('class S5 implements Traversable {}'); }
function e60(): void { eval('class S6 implements DateTimeInterface {}'); }
function e61(): void { eval('class S7 implements Countable {}'); }
function e62(): void { eval('class S8 implements Countable { function count(string $x): int { return 1; } }'); }
function e63(): void { eval('class S9 extends Closure {}'); }
function e64(): void { eval('class iterable {}'); }
function e65(): void { eval('function r(): int|integer {}'); }
function e66(): void { eval('function s(): ?mixed {}'); }
function e67(): void { eval('static $a = 1; static $a = 2;'); }
function e68(): void { eval('const X = 1; const X = 2;'); }
function e69(): void { eval('function u() { global $this; }'); }
function e70(): void { eval('list() = [1];'); }
function e71(): void { eval('unset($this);'); }
function e72(): void { eval('break;'); }
function e73(): void { eval('class T1 { use T1; }'); }
function e74(): void { eval('class T2 extends T2 {}'); }
function e75(): void { eval('trait TT { abstract private function m(): int; } class T3 { use TT; private function m(): string {} }'); }
function e76(): void { eval('function v(): static {}'); }
function e77(): void { eval('$x = fn(): static => 1;'); }
function e78(): void { eval('function w(self $x) {}'); }
function e79(): void { eval('#[\\Override] function z1() {}'); }
function e80(): void { eval('class T4 { #[\\Override] function z() {} }'); }
function e81(): void { eval('class B extends \\RefusedEvals\\Near { public function duplicate(): \\RefusedEvals\\Near {} }'); }
function e82(): void { eval('class B2 extends \\RefusedEvals\\Near { public function duplicate(): static { return $this; } }'); }
function e83(): void { eval('class B3 extends \\RefusedEvals\\Near { function last(): void {} }'); }
function e84(): void { eval('class Foo {}; class Foo {}'); }
function e85(): void { eval('class B4 extends \\RefusedEvals\\Near { /** @return int */ function other() { return "a"; } } class B5 extends B4 { /** @return string */ function other() { return "b"; } }'); }
function e86(): void { eval('/** @return void */ function docVoid() { return 1; }'); }
function e87(): void { eval('$x = fn(): never => throw new Exception;'); }
function e88(): void { eval('function &gives(array &$a) { return $a[]; }'); }
function e89(): void { eval('return 1 + 3;'); }
function e90(): void { eval('class B6 extends \\RefusedEvals\\Missing { function duplicate(): int {} }'); }
function e91(): void { eval('if (true) { class Foo3 {} } else { class Foo3 {} }'); }
function e92(): void { eval('interface HasX { const X = 1; } class HasX2 implements HasX { const X = "a"; }'); }
function e93(): void { eval('abstract class A7 implements Countable {}'); }
function e94(): void { eval('class A8 implements IteratorAggregate { function getIterator(): Iterator { return new ArrayIterator([]); } }'); }
function e95(): void { eval('function late(?int $a, int $b = null) {}'); }
function e96(): void { eval('return static fn(int $n): int => $n * 2;'); }
function e97(): void { eval('try { echo 1; } finally { return 2; }'); }
function e98(): void { eval('foreach ([1] as $v) { if ($v) { continue; } break; }'); }
function e99(): void { eval('enum Suit: string { case H = "h"; const X = self::H; static function a(): self { return self::X; } }'); }
function quoted(): void { eval("function qd(): void { return \$x; }"); }
function indented(): void
{
    eval(<<<'PHP'
        class In
        {
            public $a;
            public $a;
        }
        PHP);
}
function repeated(): void { eval('$a = 1; { break; } while ($a) { break; }'); }
function chosen(bool $flag): void { $code = $flag ? 'return 1;' : 'break;'; eval($code); }
