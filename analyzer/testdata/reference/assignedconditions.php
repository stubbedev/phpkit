<?php
namespace Assignedconditions;
use function PHPStan\dumpType;
class P { /** @var int */ public $i = 1; public $u; public ?int $n = null; }
function f(P $p, mixed $m, bool $b, array $l, string $k): void {
  $a = []; $a['x'] ??= 1; dumpType($a); $a['x'] ??= 2; dumpType($a);
  dumpType($a['y'] ?? 3); $a['y'] ??= 'z'; dumpType($a);
  $u ??= 1; dumpType($u); dumpType($w ?? 2);
  if ($b) { $v = 1; } $v ??= 'q'; dumpType($v);
  $p->u ??= 5; dumpType($p->u); $p->n ??= 5; dumpType($p->n);
  $m['x'] ??= 1; dumpType($m['x']); dumpType($m);
  $l[$k] ??= 1; dumpType($l[$k]); dumpType($l);
  $e = []; $e[$k] ??= 1; dumpType($e); $e[$k][] = 1;
  $n = null; $n ??= 4; dumpType($n);
  $q = 'abc'; dumpType($q['x'] ?? 5);
  dumpType($p->zz ?? 6);
}
