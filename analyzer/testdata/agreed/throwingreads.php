<?php
namespace Agreed\Throwingreads;
function l1(object $o, string $p): mixed { try { $line = 5; $a = $o->$p; } catch (\Error $e) { if ($e->getLine() !== $line) { throw $e; } $a = null; } return $a; }
function l2(object $o, string $p): mixed { try { $line = 5 + 2; $a = $o->$p; } catch (\Error $e) { if ($e->getLine() !== $line) { throw $e; } $a = null; } return $a; }
function l3(object $o, string $p): mixed { try { $line = 5; /** @throws \Error */ $a = $o->$p; } catch (\Error $e) { if ($e->getLine() !== $line) { throw $e; } $a = null; } return $a; }
function l4(object $o, string $p): mixed { try { $line = 5; $a = $o->p(); } catch (\Error $e) { if ($e->getLine() !== $line) { throw $e; } $a = null; } return $a; }
function l5(int $i): mixed { try { $line = $i + 2; $a = intdiv(1, $i); } catch (\Error $e) { if ($e->getLine() !== $line) { throw $e; } $a = null; } return $a; }
function l6(string $i): mixed { try { $line = $i + 2; $a = intdiv(1, 2); } catch (\Error $e) { if ($e->getLine() !== $line) { throw $e; } $a = null; } return $a; }
function l7(): int { try { $x = random_int(1, 5) / 2; $line = 3; $k = foo7(); } catch (\Exception $e) { return $line; } return 1; }
/** @throws \RuntimeException */ function foo7(): int { return 1; }
function m1(object $o): mixed { try { $line = 5; $a = $o->q; } catch (\Error $e) { echo $line; $a = null; } return $a; }
function m2(\DateTime $o): mixed { try { $line = 5; $a = $o->modify('x'); } catch (\Error $e) { echo $line; $a = null; } return $a; }
function m3(Mm $o): mixed { try { $line = 5; $a = $o->m(); } catch (\Error $e) { echo $line; $a = null; } return $a; }
function m5(Mm $o): mixed { try { $line = 5; $a = m6(); } catch (\Error $e) { echo $line; $a = null; } return $a; }
function m7(object $o, string $p): mixed { try { $line = 5; $a = $o->$p; } catch (\Throwable $e) { echo $line; $a = null; } return $a; }
function m6(): int { return rand(); }
class Mm { public int $q = 1; public function m(): int { return rand(); } }
class J2 { private array $n = [];
 function a(): void { try { $r = new self(); $r->n = []; } finally { $r->n = [1]; } }
 function a2(): void { try { $r = new self(); echo $r->n; } finally { $r->n = [1]; } }
 function b(): void { $this->n['x'] = 1; try { $r = new J2(); $r->n = []; rand(); } finally { echo count($r->n); } }
}
class J3 { function __construct() { if (rand()) { throw new \Exception; } } function a(): void { try { $r = new self(); } finally { echo count([$r]); } } }
function dr(object $o, string $p, array $a): void { $r = &$o->$p['x']; $q = &$a[$o->$p]; try { $z = 1; echo $o->$p; echo $o->$p['x']; $r = 2; $o->$p['x'] = 3; } catch (\Error $e) { echo $z; } finally { echo $o->$p; } }
