<?php
namespace Calledcaptures;
use function PHPStan\dumpType;
function f(bool $b, string $z): void {
  $a = 'x'; $f = function () use (&$a): void { $a = 'y'; }; $f(); dumpType($a);
  $c = 0; $f = function () use (&$c): void { $c = 5; }; $f(); dumpType($c);
  $d = 5; $f = function () use (&$d): void { $d = 0; }; $f(); dumpType($d);
  $e = 0; $f = function () use (&$e): void { $e++; }; $f(); dumpType($e);
  $g = null; $f = function () use (&$g, $b): void { $g = $b ? 'p' : 'q'; }; $f(); dumpType($g);
  $h = false; $f = function () use (&$h): void { $h = true; }; $f(); dumpType($h);
  $i = 'x'; $f = function () use (&$i, $z): void { $i = $z; }; $f(); dumpType($i);
  $j = []; $f = function () use (&$j): void { $j[] = 1; }; $f(); dumpType($j);
  $k = ['a' => 1]; $f = function () use (&$k): void { $k['a'] = 2; }; $f(); dumpType($k);
  $l = 'x'; $f = function () use (&$l, $b): void { if ($b) { $l = 'y'; } }; $f(); dumpType($l);
  $m = 'x'; array_map(function (int $q) use (&$m): void { $m = 'y'; }, [1]); dumpType($m);
  $n = 'x'; $f = function () use (&$n): void { $n = 'x'; }; $f(); dumpType($n);
  $o = null; $f = function () use (&$o): void { if ($o === null) { $o = 'a'; } else { $o = 'b'; } }; $f(); dumpType($o);
  $p = 1.5; $f = function () use (&$p): void { $p = 2.5; }; $f(); dumpType($p);
  $r = 0; $f = function () use (&$r, $b): void { if ($b) { $r = 1; } }; $f(); dumpType($r);
}
