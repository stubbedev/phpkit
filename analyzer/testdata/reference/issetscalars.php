<?php
namespace Issetscalars;
use function PHPStan\dumpType;
class O { public ?int $n = null; }
class T {
 /** @var array<string, int> */ public array $c = [];
 /** @var array<string, array<int>> */ public array $n = [];
 function a(mixed $m): void { $this->c[$m] += 1; }
 function b(mixed $m): void { $this->c[$m]++; }
 function c(mixed $m): void { $this->c[$m] ??= 1; }
 function d(mixed $m): void { $this->n[$m] ??= []; }
 function e(mixed $m): void { $this->n[$m][] = 1; }
 function f(mixed $m): void { $this->n[$m][$m] = 1; }
 function g(mixed $m): void { $this->c[$m] = 1; }
 function h(string $m): void { $this->c[$m] .= 'x'; }
 function i(string $m): void { $this->c[$m] ??= 'x'; }
 function j(string $m): void { $this->c[$m] += 1.5; }
 function k(int $m): void { $this->c[$m] += 1; }
 function l(int $m): void { $this->c[$m] ??= 1; }
 function m(int $m): void { $this->c[$m] = 1; }
}
function b(object $o, O|string $os, string $s, ?string $ns, ?O $on): void {
  if (isset($s->b)) { echo 1; }
  if (isset($ns->b)) { echo 1; }
  if (isset($s->b->c)) { echo 1; }
  if (isset($os->n->c)) { echo 1; }
  if (empty($os->n)) { echo 1; }
  echo $os->n ?? 1;
  echo $os?->n;
  if (isset($os->n)) { dumpType($os); }
  if (isset($o->zz)) { dumpType($o); strlen($o); echo $o->zz; }
}
class P {
  function __construct(/** @var array<int> */ private array $p = [], /** @var array<int> */ public $q = [], /** @var array<int> $r */ protected array $r = [], /** some text @var array<int> */ protected array $s = [], /** @var int */ protected array $t = []) {}
  function f(): void { dumpType($this->p, $this->q, $this->r, $this->s, $this->t); }
}
