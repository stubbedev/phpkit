<?php
namespace Agreed\Taggedmethods;
/** @method static setCookie(string $n, int|null $e, bool $p = false)
 *  @method self del(string $n) */
interface R { function setCookie(string $n, int $e); function del(string $n); function other(): int; }
interface P { function setCookie(string $n, int $e); function del(string $n); }
/** @method static setCookie(string $n, int|null $e, bool $p = false)
 *  @method self del(string $n) */
interface Q extends P { }
/** @method static setCookie(string $n, int|null $e, bool $p = false)
 *  @method self del(string $n) */
abstract class A { abstract function setCookie(string $n, int $e); function del(string $n) { return 1; } }
interface R2 extends R { }
function r(R $r): void { $r->setCookie('a', 1, true); $r->setCookie('a', null, p: true); $r->del(); \Agreed\shown($r->setCookie('a', 1)); \Agreed\shown($r->del('a')); $r->setCookie('a', 'x'); }
function r2(R2 $r): void { $r->setCookie('a', 1, true); $r->setCookie('a', null, p: true); $r->del(); \Agreed\shown($r->setCookie('a', 1)); \Agreed\shown($r->del('a')); $r->setCookie('a', 'x'); }
function q(Q $r): void { $r->setCookie('a', 1, true); $r->setCookie('a', null, p: true); $r->del(); \Agreed\shown($r->setCookie('a', 1)); \Agreed\shown($r->del('a')); $r->setCookie('a', 'x'); }
function a(A $r): void { $r->setCookie('a', 1, true); $r->setCookie('a', null, p: true); $r->del(); \Agreed\shown($r->setCookie('a', 1)); $r->setCookie('a', 'x'); }
class I1 implements R { function setCookie(string $n, int $e) { return $this; } function del(string $n) { return $this; } function other(): int { return 1; } }
class I2 implements R { function setCookie(string $n, ?int $e, bool $p = false) { return $this; } function del(string $n) { return $this; } }
class I3 implements R { function setCookie(string $n) { return $this; } function del(string $n) { return $this; } function other(): int { return 1; } }
function i(I1 $i): void { $i->setCookie('a', null); $i->setCookie('a', 1, true); }
