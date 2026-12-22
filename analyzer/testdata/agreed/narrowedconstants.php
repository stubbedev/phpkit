<?php
namespace Agreed\Narrowedconstants;
class A { public int $x = 1; }
function u(A $a): void { \Agreed\shown(PHP_VERSION_ID);
 if (PHP_VERSION_ID < 80200) { \Agreed\shown(PHP_VERSION_ID); unset($a->x); return; }
 \Agreed\shown(PHP_VERSION_ID); unset($a->x);
 if (PHP_VERSION_ID >= 80400) { \Agreed\shown(PHP_VERSION_ID); unset($a->x); }
 \Agreed\shown(\PHP_VERSION_ID); }
function v(A $a, bool $b): void { if ($b || PHP_VERSION_ID < 80200) { return; } \Agreed\shown(PHP_VERSION_ID); unset($a->x); }
function w(A $a, string $s): void {
 if (PHP_OS_FAMILY === 'Windows') { \Agreed\shown(PHP_OS_FAMILY); if (\PHP_OS_FAMILY === 'Linux') { echo 1; } } else { \Agreed\shown(PHP_OS_FAMILY); }
 if (DIRECTORY_SEPARATOR === '\\') { \Agreed\shown(DIRECTORY_SEPARATOR); $a->x = 3; foo($a); \Agreed\shown(DIRECTORY_SEPARATOR); if (DIRECTORY_SEPARATOR !== '/') { echo 2; } } \Agreed\shown(DIRECTORY_SEPARATOR);
 if (\PHP_VERSION_ID >= 80400) { $f = function () { \Agreed\shown(PHP_VERSION_ID); }; $g = fn () => \Agreed\shown(PHP_VERSION_ID); $h = static fn () => \Agreed\shown(PHP_VERSION_ID); }
 if (PHP_VERSION_ID >= 80400 && PHP_VERSION_ID < 80500) { \Agreed\shown(PHP_VERSION_ID); }
 if (PHP_SAPI === 'cli') {  return; } 
 if (PHP_MAJOR_VERSION >= 8) { \Agreed\shown([PHP_MAJOR_VERSION, PHP_VERSION_ID]); unset($a->x); } else { \Agreed\shown([PHP_MAJOR_VERSION, PHP_VERSION_ID]); }
 if (PHP_DEBUG) { \Agreed\shown(PHP_DEBUG); } else { \Agreed\shown(PHP_DEBUG); }
 for ($i = 0; $i < 3; $i++) { if (PHP_VERSION_ID < 80100) { continue; } \Agreed\shown(PHP_VERSION_ID); }
}
function foo(A $a): void {}
