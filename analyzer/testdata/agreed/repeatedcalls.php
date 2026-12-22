<?php
namespace Agreed\Repeatedcalls;
class V {}
class P {
 static function out(int $i = 0): ?V { return null; }
 /** @phpstan-impure */ static function imp(): ?V { return null; }
 static function nothing(): void {}
 static function other(): int { return 1; }
 static ?P $i = null;
 static function inst(): ?self { return null; }
 function foo(): ?V { return null; }
 function a(): void { if (static::out() !== null) { \Agreed\shown(static::out()); \Agreed\shown(self::out()); \Agreed\shown(P::out()); \Agreed\shown(\Agreed\Repeatedcalls\P::out()); static::nothing(); \Agreed\shown(static::out()); static::other(); \Agreed\shown(static::out()); \Agreed\shown(static::out(0)); } }
 function b(int $i): void { if (P::out($i)) { \Agreed\shown(P::out($i)); $i++; \Agreed\shown(P::out($i)); } if (P::imp()) { \Agreed\shown(P::imp()); } if (P::out(...) instanceof \Closure) {} }
 function c(): void { if (self::inst()) { \Agreed\shown(self::inst()->foo()); if (self::inst()->foo()) { \Agreed\shown(self::inst()->foo()); } } if (self::inst()?->foo() !== null) { \Agreed\shown(self::inst()); \Agreed\shown(self::inst()->foo()); } }
 function d(): void { if (fun() !== null) { \Agreed\shown(fun()); \Agreed\shown(\Agreed\Repeatedcalls\fun()); \Agreed\shown(fun(1)); noop(); \Agreed\shown(fun()); } if (imp()) { \Agreed\shown(imp()); } if (fun(2)) { return; } \Agreed\shown(fun(2)); }
 function j(string $s): void { $v = fun(); if (!$v = fun(3)) { return; } \Agreed\shown(fun(3)); if (is_null($u = fun(4))) { return; } \Agreed\shown(fun(4)); \Agreed\shown($u); if (isset($q)) {} \Agreed\shown(fun(5) ?? 1); assert(fun(6) !== null); \Agreed\shown(fun(6)); while (fun(7)) { \Agreed\shown(fun(7)); } \Agreed\shown(fun(7)); }
}
function fun(int $i = 0): ?V { return null; }
function noop(): void {}
/** @phpstan-impure */ function imp(): ?V { return null; }
/** @return mixed */ function config(string $k) { return 1; }
