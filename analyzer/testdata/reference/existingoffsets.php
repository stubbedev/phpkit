<?php
namespace Existingoffsets;
use function PHPStan\dumpType;
class T {
 /** @var array<string, int> */ public array $c = [];
 /** @var array<string, array<int>> */ public array $n = [];
 function a(mixed $m): void { $this->c[$m] = 1;
   $this->c[$m] = 1;
   dumpType($this->c);
   $this->c[$m] += 1;
   dumpType($this->c);
   $this->c[$m]++; }
 function b(mixed $m, mixed $o): void { $this->c[$m] = 1;
   $this->c[$o] += 1; }
 function c(mixed $m): void { $this->c[$m] = 1;
   $this->c[$m] ??= 1; }
 function d(int $m): void { $this->c[$m] = 1;
   $this->c[$m] += 1;
   $this->c[$m] += 1; }
 function e(int $m): void { $this->c[$m] = 1;
   $this->c[$m] = 1; }
 function f(int $m): void { $this->c[$m] += 1;
   $this->c[$m] += 1; }
}
class U {
 /** @var array<string, int> */ public array $c = [];
 /** @var array{a: int, b?: int} */ public array $s = ['a' => 1];
 /** @var array<int, int> */ public static array $z = [];
 function a(): void { $this->c['a'] = 1;
   $this->c['a'] = 'x'; }
 function b(string $m): void { $this->c[$m] = 1;
   $this->c[$m] = 'x'; }
 function c(): void { $this->s['b'] = 1;
   $this->s['b'] = 'x';
   $this->s['c'] = 1;
   $this->s['c'] = 1; }
 function d(int $m): void { if (isset($this->c[$m])) { $this->c[$m] = 2; } }
 function f(int $m): void { $this->c[$m] = 1;
   $this->g();
   $this->c[$m] = 1; }
 function g(): void { $this->c = []; }
}
