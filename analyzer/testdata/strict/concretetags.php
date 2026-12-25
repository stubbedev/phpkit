<?php
namespace Strict\Concretetags;
/** @method static setCookie(string $n, int|null $e, bool $p = false) */
class C { function setCookie(string $n, int $e) { return 1; } }
/** @method static setCookie(string $n, int|null $e, bool $p = false) */
class D extends C { }
function c(C $r): void { $r->setCookie('a', 1, true); }
function c1(C $r): void { $r->setCookie('a', null); }
function d(D $r): void { $r->setCookie('a', 1, true); }
function d1(D $r): void { $r->setCookie('a', null); }
