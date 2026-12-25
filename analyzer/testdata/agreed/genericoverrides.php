<?php
namespace Agreed\Genericoverrides;
class A {} class B extends A {} final class C {}
/** @template T */
interface Box { /** @return T */ public function get(); }
/** @template-covariant T */
interface Cov { /** @return T */ public function get(); }
interface M {
    /** @return Box<A> */ public function a();
    /** @return Box<A> */ public function b();
    /** @return Box<A> */ public function c();
    /** @return Box<A> */ public function d();
    /** @return Cov<A> */ public function e();
    /** @return Cov<A> */ public function f();
    /** @return Box<int> */ public function g();
    /** @return Box<int|string> */ public function h();
    /** @return Box<mixed> */ public function i();
    /** @return Box<object>|null */ public function j();
    /** @param Box<A> $x */ public function k($x): void;
    /** @param Box<B> $x */ public function l($x): void;
}
/** @extends Box<B> */ interface BoxB extends Box {}
/** @extends Box<A> */ interface BoxA extends Box {}
interface N extends M {
    public function a(): BoxB;
    public function b(): BoxA;
    /** @return Box<B> */ public function c();
    /** @return Box<C> */ public function d();
    /** @return Cov<B> */ public function e();
    /** @return Cov<C> */ public function f();
    /** @return Box<5> */ public function g();
    /** @return Box<int> */ public function h();
    public function i(): BoxB;
    public function j(): ?BoxB;
    /** @param Box<B> $x */ public function k($x): void;
    /** @param Box<A> $x */ public function l($x): void;
}
interface O extends M {
    public function a(): Box;
    /** @return BoxA|BoxB */ public function b();
    /** @return Box */ public function c();
    /** @return Box<mixed> */ public function d();
}
