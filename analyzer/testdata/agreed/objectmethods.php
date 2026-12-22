<?php
namespace Agreed\Objectmethods;
class S { /** @var list<array{string,string}> */ private array $t = []; private int $pos = 0; public ?S $next = null; public int $o = 0; public static int $st = 0;
 private function w(): ?string { return $this->t[$this->pos][0] ?? null; }
 function a(): void { if ($this->w() === 'on') { $this->pos++; \Agreed\shown($this->w()); } }
 function b(): void { if ($this->w() === 'on') { $this->pos += 1; \Agreed\shown($this->w()); } }
 function c(): void { if ($this->w() === 'on') { $this->pos = 1; \Agreed\shown($this->w()); } }
 function d(): void { if ($this->w() === 'on') { ++$this->pos; \Agreed\shown($this->w()); } }
 function e(): void { if ($this->w() === 'on') { $this->t[] = ['a', 'b']; \Agreed\shown($this->w()); } }
 function f(): void { if ($this->w() === 'on') { $this->next->o = 1; \Agreed\shown($this->w()); } }
 function g(): void { if ($this->w() === 'on') { $this->next->o++; \Agreed\shown($this->w()); } }
 function h(): void { if ($this->w() === 'on') { self::$st++; \Agreed\shown($this->w()); } }
 function i(): void { if ($this->w() === 'on') { unset($this->t[1]); \Agreed\shown($this->w()); } }
 function j(): void { if ($this->w() === 'on') { $x = $this->t[$this->pos++]; \Agreed\shown($this->w()); } }
 function k(): void { if ($this->w() === 'on') { $this->next?->a(); \Agreed\shown($this->w()); } }
 function l(): void { if ($this->w() !== 'on') { return; } while ($this->w() !== ',') { $this->pos++; } \Agreed\shown($this->w()); }
 function m(S $x): void { if ($x->w() === 'on') { $x->pos++; \Agreed\shown($x->w()); } }
}
/** @psalm-immutable */ trait T { public ?int $a = null; /** @readonly */ public ?int $b = null; public int $c = 1; function __construct() { $this->a = 1; } function z(): void { $this->b = 3; } }
class U { use T; }
/** @psalm-immutable */ final class V { use T; public ?int $d = null; /** @readonly */ public ?int $e = null; }
/** @phpstan-readonly */ class VV { /** @readonly */ public int $q = 1; }
class H { /** @param class-string<HI> $h */ function x(array $hs, string $h, HE $e): void { C::timed([$h, 'on'], $e, $h); }
 /** @param list<class-string<HI>> $hs */ function y(array $hs, HE $e): void { foreach ($hs as $h) {    C::timed([$h, 'nope'], $e, $h); } } }
interface HI { static function on(HE $e): void; static function off(HE $e): ?bool; }
class HE {}
class C { /** @template E of object
 * @template R
 * @param callable(E): R $f
 * @param E $e
 * @return R */ static function timed(callable $f, object $e, string $c): mixed { return $f($e); } }
