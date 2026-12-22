<?php
namespace Agreed\Lateconstants;
class A { const F_A = 1; const F_B = 2; /** @var string */ const D = 'x'; const int T = 5; /** @var array<int> */ const G = [1]; /** @var int */ const H = 5;
 /** @return static::F_* */ function a() { return 1; }
 /** @return self::F_* */ function b() { return 1; }
 /** @return static::D */ function c() { return 'x'; }
 /** @return self::D */ function d() { return 'x'; }
 /** @return static::T */ function e() { return 5; }
 /** @return static::G */ function g() { return [1]; }
 /** @return static::H */ function h() { return 5; }
 /** @return static::F_A */ function i() { return 1; }
 /** @return static::NOPE */ function j() { return 1; }
 /** @param static::F_* $x */ function k($x): void { \Agreed\shown($x); \Agreed\shown(static::T); \Agreed\shown(static::D); \Agreed\shown(static::H); \Agreed\shown(self::H); \Agreed\shown(static::F_A); }
 function t(): void { \Agreed\shown($this->a()); \Agreed\shown($this->b()); \Agreed\shown($this->c()); \Agreed\shown($this->d()); \Agreed\shown($this->e()); \Agreed\shown($this->g()); \Agreed\shown($this->h()); \Agreed\shown($this->i()); \Agreed\shown($this->j()); }
}
final class B extends A { const F_C = 3; const F_A = 'z'; const D = 'q';
 /** @return static::F_* */ function a() { return 1; }
 }
class C extends A { const F_A = 'z'; const D = 'q'; }
function f(A $a, B $b, C $c): void {
 \Agreed\shown($a->a()); \Agreed\shown($b->a());
 \Agreed\shown($c->a());
 \Agreed\shown($b->i());
 \Agreed\shown($c->i());
 \Agreed\shown($c->c());
}
