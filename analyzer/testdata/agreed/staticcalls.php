<?php
namespace Agreed\Staticcalls;
class Q { static function out(): ?V { return null; } function v(): void {} function w(): int { return 1; } static function sv(): void {} static ?V $s = null;
 function a(): void { if (static::out()) { $this->v(); \Agreed\shown(static::out()); } }
 function b(): void { if (static::out()) { $this->w(); \Agreed\shown(static::out()); } }
 function c(): void { if (static::out()) { R::nothing(); \Agreed\shown(static::out()); } }
 function d(): void { if (R::out()) { $this->v(); \Agreed\shown(R::out()); } }
 function e(): void { if (R::out()) { R::nothing(); \Agreed\shown(R::out()); } }
 function f(R $r): void { if (R::out()) { $r->v(); \Agreed\shown(R::out()); } }
 function h(): void { if (static::out()) { $f = function () { \Agreed\shown(static::out()); }; $g = fn() => \Agreed\shown(static::out()); static::$s = null; \Agreed\shown(static::out()); self::$s = new V; \Agreed\shown(static::out()); } }
 function i($x): void { if (static::out()) { $this->zz = 1; \Agreed\shown(static::out()); } if ($this->w() === 1) { \Agreed\shown($this->w()); } if (R::out()) { foreach ([1, 2] as $q) { \Agreed\shown(R::out()); R::nothing(); } \Agreed\shown(R::out()); } if (self::out()) { self::sv(); \Agreed\shown(self::out()); } if (Q::out()) { self::sv(); \Agreed\shown(Q::out()); } if (Q::out()) { R::nothing(); \Agreed\shown(Q::out()); } }
}
class R { static function out(): ?V { return null; } static function nothing(): void {} function v(): void {} function __construct() { echo 1; } }
