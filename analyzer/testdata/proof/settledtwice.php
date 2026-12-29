<?php
namespace SettledTwice;
final class A { public readonly int $n; public function __construct() { $this->n = 1; } public function __clone() { $this->n = 5; } }
final class P { public function __construct(public readonly int $n) {} public function __clone() { $this->n = 5; } }
final class W { public int $n = 0; public function __construct() { $this->n = 1; } public function __clone() { $this->n = 5; } }
class Base { public function __construct(public readonly int $n) {} public function __clone() { $this->n = 5; } }
final class Child extends Base { public function __construct() { parent::__construct(2); } public function __clone() { parent::__clone(); }
    public function again(): void { parent::__construct(3); }
    public function copy(): void { parent::__clone(); } }
final class NoClone { public function __construct(public readonly int $n) {} public function __clone() {} }
function a(A $a): void { $a->__clone(); }
function b(A $a): void { $a->__construct(); }
function c(P $p): P { return clone $p; }
function d(P $p): void { $p->__clone(); }
function e(P $p): void { $p->__construct(3); }
function f(W $w): void { $w->__clone(); $w->__construct(); }
function g(Child $c): void { $c->again(); }
function h(Child $c): void { $c->copy(); }
function i(NoClone $c): void { $c->__clone(); }
function j(Child $c): Child { return clone $c; }
$w = [fn() => a(new A()), fn() => b(new A()), fn() => c(new P(1)), fn() => d(new P(1)), fn() => e(new P(1)), fn() => f(new W()), fn() => g(new Child()), fn() => h(new Child()), fn() => i(new NoClone(1)), fn() => j(new Child())];
foreach ($w as $i => $f) {
    try {
        $f();
        echo $i, " ok\n";
    } catch (\Error $t) {
        echo $i, ' ', $t->getMessage(), "\n";
    }
}
