<?php
namespace Agreed\Backwardgotos;
function g1(int $n): void { $a = 0; $first = true; $z = null;
 again: $a++; if ($a === 1) { echo 'one'; } if ($first) { echo 'f'; } if ($z === null) { echo 'n'; }
 if ($a < $n) { $first = false; $z = 5; goto again; }
 if ($a === 7) { echo 7; } }
function g2(int $n): void { $a = 0; again: $a++; try { if (rand()) { return; } throw new \Exception; } catch (\Exception $e) { if ($a < 5) { goto again; } } echo $a; }
function g3(): void { goto end; $x = 1; end: echo 1; }
function g4(array $q): void { retry: $r = array_shift($q); if ($r === null) { return; } foreach ($q as $v) { if ($v) { goto retry; } } $q = []; goto retry; }
function g5(): void { a: $x = 1; b: if (rand()) { goto a; } if (rand()) { $x = 2; goto b; } if ($x === 1) { echo 1; } }
interface Control { /** @return list<string> */ public function errors(): array; }
class Base implements Control { public function errors(): array { return []; } public function option(): ?string { return 'a'; } public function form(): Form { return new Form; } }
class Form { public function get(string $n): object { return new \ArrayObject([$n]); } }
/** @return list<string> */
function replaced(Base $c): array { $e = []; again: $e = [...$e, ...$c->errors()]; if ($n = $c->option()) { $c = $c->form()->get($n); assert($c instanceof Control); goto again; } return $e; }
function captured(): void { $n = 0; $f = function () use (&$n): void { $i = 0; more: $i++; if ($i === 1) { $n++; goto more; } if ($i === 2) { \Agreed\shown($i); } }; $f(); }
function nested(int $n): void { $a = 0; $seen = false; top: foreach ([1, 2, 3] as $v) { $a += $v; if ($a > $n) { $seen = true; goto done; } if (rand()) { goto top; } } done: if ($seen) { echo $a; } \Agreed\shown($seen); }
$i = 0;
$first = true;
again:
$i++;
if ($first) { echo 'f'; }
function between(int $i): int { return $i; }
class Between { public function m(): void { $a = 0; back: $a++; if ($a === 1) { echo 1; } if ($a < 3) { goto back; } } }
if ($i < 3) { $first = false; goto again; }
if ($i === 1) { echo $i; }
