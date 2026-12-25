<?php
namespace Agreed\Coalescedassignments;
function f1(?int $a): void { $a ??= ($c = 1); echo $c; }
function f2(?int $a): void { $c = 'x'; $a ??= ($c = 1); \Agreed\shown($c); }
function f3(?int $a): void { $b = $a ?? ($c = 1); echo $c, $b; }
class K { public ?int $p = null; public function m(): void { $this->p ??= ($c = 1); echo $c; if ($this->p) { echo 1; } } 
 public function n(?K $k): void { $k->p ??= $this->mk($c); echo $c; }
 public function mk(int &$x): int { $x = 1; return 2; } }
/** @param array<string, int> $arr */
function f4(array $arr): void { $arr['x'] ??= ($c = 1); echo $c; }
function f6(?int $a): void { $a ??= throw new \Exception; \Agreed\shown($a); $x = 1; }
function f7(?string $l): string { static $c = null; $c ??= $l ?? 'd'; return $c; }
function g1(?int $a): void { $b = $a ?? ($c = 1); echo $c; echo $b; }
function g2(?int $a): void { $b = $a ?? ($c = 1); echo $c; }
function g3(?int $a): void { echo $a ?? ($c = 1); echo $c; }
function g4(?int $a): int { return $a ?? ($c = 1) + $c; }
function sure(?int $a, bool $b): int
{
    $c = 1;
    $a ??= $b ? $c : 2;
    $d = $a ?? $c;
    return $c + $d;
}
function thrown(?int $a): int
{
    $b = $a ?? throw new \Exception();
    return $b;
}
