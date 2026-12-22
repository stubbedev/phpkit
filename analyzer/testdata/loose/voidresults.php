<?php

namespace App\VoidResults;

class V { public function vd(): void {} public function vi(): int { return 1; } public static function vs(): void {} /** @return null */ public function nl() { return null; } }
class W { public function vd(): int { return 1; } }
/** @param V|W $vw
 * @param V|W|null $vwn */
function useVoid(?V $q, V $v, object $vw, $vwn, bool $b): void {
    $x = $q?->vd();
    $x = $q->vd();
    $x = $v?->vd();
    $x = $q?->vi();
    $x = $vw->vd();
    $x = $vwn?->vd();
    $q?->vd();
    $b ? $q?->vd() : 1;
    $b && $q?->vd();
    echo $q?->vd();
    taken($q?->vd());
    if ($q?->vd()) { }
    $x = $q?->vd() ?? 1;
    $x = [$q?->vd()];
    $x = $b ? $q?->vd() : null;
    return $q?->vd();
}
function taken(mixed $x): void {}
function arrows(?V $q, \Closure $c): mixed { $f = fn() => $q?->vd(); $f(); $x = $f(); $x = $q::vs(); $x = $q?->vd(...); return $q?->vd(); }
/** @param \Closure(): void $c
 * @param (\Closure(): void)|null $cn */
function closures(\Closure $c, ?\Closure $cn): void { $x = $c(); $x = $cn(); $x = match(true) { default => $c() }; }
/** @return void */
function vdoc() {}
/** @return void|int */
function vint() {}
function documented(): void { $x = vdoc(); $y = vint(); }
function bodies(?V $q, V $v): void {
    $f = fn() => $q?->vd();
    $f = fn() => $v->vd();
    $x = ($q)?->vd()?->foo();
}
