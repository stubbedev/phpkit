<?php
namespace Loopednests;
final class Nothing {}
/** @param Nothing $type */
function show($type): void {}
/** @param array<int, string> $lines */
function a(array $lines, array $x, int $n): void {
    $u = [];
    for ($k = 0; $k < $n; ++$k) { foreach ($lines as $l => $line) {
        $u[$k][$l]['c'] = $line;
    } }
    show($u);
}
/** @param array<int, string> $lines */
function b(array $lines, array $x, int $k, int $n): void {
    $u = [];
    while ($n--) { foreach ($lines as $l => $line) {
        if (!\array_key_exists($k, $u) || !\array_key_exists($l, $u[$k])) { $u[$k][$l] = $x; }
        $u[$k][$l]['c'] = $line;
    } }
    show($u);
}
/** @param array<int, string> $lines */
function c(array $lines, array $x, int $l, int $n): void {
    $u = [];
    for ($k = 0; $k < $n; ++$k) {
        if (!\array_key_exists($k, $u) || !\array_key_exists($l, $u[$k])) { $u[$k][$l] = $x; }
        $u[$k][$l]['c'] = 1;
    }
    show($u);
}
/** @param array<int, string> $lines */
function d(array $lines, array $x, int $l, int $n): void {
    $u = [];
    for ($k = 0; $k < $n; ++$k) {
        $u[$k][$l] = $x;
        show($u);
        $u[$k][$l]['c'] = 1;
        show($u);
    }
}
/** @param array<int, string> $lines */
function e(array $lines, array $x, int $l, int $n, int $k): void {
    $u = [];
    while ($n--) {
        if (!\array_key_exists($k, $u) || !\array_key_exists($l, $u[$k])) { $u[$k][$l] = $x; }
        foreach ($lines as $line) { $u[$k][$l]['c'] = $line; }
    }
    show($u);
}
