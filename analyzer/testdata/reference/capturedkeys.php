<?php
namespace Capturedkeys;
class T {
 /** @var array<string, int> */ public array $c = [];
 function f(mixed $m, array $plain, $im): void {
  $r = [];
  $f = function ($k) use (&$r) { \PHPStan\dumpType($r); $r[$k] = 1; \PHPStan\dumpType($r); };
  $s = []; 
  array_map(function ($k) use (&$s) { \PHPStan\dumpType($s); $s[$k] = 1; \PHPStan\dumpType($s); }, $plain);
  $t = $plain; 
  array_map(function ($k) use (&$t) { \PHPStan\dumpType($t); if (!$t[$k] instanceof T) { $t[$k] = 1; } \PHPStan\dumpType($t); }, $plain);
  $u = $this->c;
  array_map(function ($k) use (&$u) { \PHPStan\dumpType($u); $u[$k] = 1; \PHPStan\dumpType($u); }, $plain);
  $w = [];
  foreach ($plain as $k) { $w[$k] = 1; \PHPStan\dumpType($w); }
  $w = []; $w[$im] = 1; \PHPStan\dumpType($w);
  $w = []; $w[$im] = 1; $w[$m] = 1;
  $x = ['a' => 1]; $x[$im] = 1; \PHPStan\dumpType($x);
 }}
