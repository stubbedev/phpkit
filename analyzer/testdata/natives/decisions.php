<?php
namespace NativeDecisions;
class A {} class B {}
class P { /** @var list<array{A, int}> */ private array $m = []; 
/** @param A|B $x @param A $z */
function f($x, $z): string {
 return match (true) { $x instanceof A => 'a', $x instanceof B => 'b' };
}
/** @param A|B $x @param A $z */
function g($x, $z): string {
 if ($z instanceof A) { echo 1; }
 if ($x instanceof A) { return 'a'; }
 if ($x instanceof B) { return 'b'; }
 return 'c';
}
/** @param A $z @param A|B $x */
function h($z, $x): string {
 $q = match (true) { $z instanceof A => 'a', default => 'c' };
 $q = match (true) { $x instanceof A => 'a', $x instanceof B => 'b', default => 'c' };
 $q = match (true) { $x instanceof A => 'a', is_object($x) => 'b', default => 'c' };
 while (rand(0, 1)) { if ($z instanceof A) { echo 1; } if ($z === null) { echo 1; } }
 $i = 0;
 while ($i < count($this->m)) { [$r, $t] = $this->m[$i]; var_dump($r); if ($r instanceof A) { echo 2; }  if (! $r instanceof A && $r instanceof B) { $r = new A; } $i++; }
 foreach ($this->m as [$r]) { if (! $r instanceof A && $r instanceof B) { $r = new A; } }
 return $z ? 'a' : 'b';
}
/** @param array<int, callable> $c @param list<int> $l */
function i(array $c, array $l, int $n): void {
 for (;;) { if ($n) { $k = $c[$n]; if ($k !== null) { $k(1); } var_dump($k); if ($k !== null) { echo 1; } } }
}
/** @param positive-int $p @param A $a @param list<int> $l @param non-empty-list<int> $ne */
function j(int $p, ?A $a, array $l, array $ne): void {
 $p > 0; if ($p > 0) { echo 1; } if ($p === 0) { echo 1; } if (is_int($p)) { echo 1; } if ($p) { echo 1; }
 echo $a?->x; if ($a) { echo 1; } if ($ne) { echo 1; } if (!$ne) { echo 1; } echo $ne === [] ? 1 : 2; array_values($l); array_filter([1,2]);
 if (in_array(1, ['a'], true)) { echo 1; } if ($p && $ne) { echo 1; } if ($p == 0 || !$ne) { echo 1; } $u = $a ?? 1; if (isset($a)) { echo 1; } if (empty($ne)) { echo 1; }
 do { echo 1; } while ($p); while ($p === 0) { echo 1; } $x = $a ?: 1; if ($p xor 1) { echo 1; }
 switch ($p) { case 0: echo 1; case 'a': echo 1; }
}
}
