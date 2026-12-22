<?php
namespace Agreed\Platformchecks;
class A { public int $x = 1; }
function a(A $i, bool $q): void { if ($q || PHP_VERSION_ID < 80200) { return; } \Agreed\shown(PHP_VERSION_ID); unset($i->x); }
function b(A $i, bool $q): void { if (PHP_VERSION_ID < 80200) { return; } \Agreed\shown(PHP_VERSION_ID); unset($i->x); }
function c(A $i, bool $q): void { if (PHP_VERSION_ID < 80200 || $q) { return; } \Agreed\shown(PHP_VERSION_ID); unset($i->x); }
function d(A $i, bool $q): void { if (PHP_VERSION_ID < 80200) { return; } if ($q) { \Agreed\shown(PHP_VERSION_ID); unset($i->x); } }
function e(A $i, bool $q): void { if (PHP_VERSION_ID < 80200) { return; } if ($q) { $j = clone $i; \Agreed\shown(PHP_VERSION_ID); unset($j->x); } unset($i->x); }
function f(A $i, bool $q): void { if (PHP_VERSION_ID < 8_02_00) { return; } unset($i->x); }
function g(A $i, bool $q): void { if (PHP_VERSION_ID < 80200) { return; } $q = 1; \Agreed\shown(PHP_VERSION_ID); unset($i->x); foo(); unset($i->x); }
function foo(): void { echo 1; }
