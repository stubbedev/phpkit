<?php
namespace Existingkeys;
final class Nothing {}
/** @param Nothing $type */
function show($type): void {}
/**
 * @param 0|1 $k
 * @param array<int> $x*/
function a(int $k, array $x, int $l): void {
    $u = [];
    $u[0][$l] = $x; show($u);
    if (\array_key_exists($k, $u)) { show($u); show($u[$k]); }
    if (\array_key_exists($k, $u) && \array_key_exists($l, $u[$k])) { show($u); show($u[$k]); show($u[$k][$l]); }
    if (!\array_key_exists($k, $u) || !\array_key_exists($l, $u[$k])) { show($u); $u[$k][$l] = $x; show($u); show($u[$k]);}
    show($u); show($u[$k]);
    show($u[$k][$l]);
    $u[$k][$l]['c'] = 1;
}
/**
 * @param int<0, max> $k
 * @param array<int> $x
 * @param array<int, non-empty-array<int, array<int>>> $u*/
function b(int $k, array $x, int $l, array $u): void {
    if (\array_key_exists($k, $u) && \array_key_exists($l, $u[$k])) { show($u); show($u[$k]); show($u[$k][$l]); }
    if (!\array_key_exists($k, $u) || !\array_key_exists($l, $u[$k])) { show($u); $u[$k][$l] = $x; show($u); show($u[$k]);}
    show($u); show($u[$k]);
    show($u[$k][$l]);
}
/**
 * @param array<int> $x */
function c(int $k, array $x, int $l): void {
    $u = [];
    $k = 0;
    $u[$k][$l]['c'] = 1; show($u);
    $k++; show($u);
    show($u);
    $u[$k][$l]['c'] = 1; show($u);
}
