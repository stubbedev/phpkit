<?php
namespace Chainedreads;
use function PHPStan\dumpType;
class N { public ?int $v = null; public ?N $next = null; public ?string $s = null;}
class Conf {
    private ?N $node = null;
    public function a(): void { $this->node = new N(); }
    public function d(N $n, ?int $l, ?string $t): void {
        if (null !== $this->node?->v) { dumpType($this->node->v); }
        if ($this->node?->v) { dumpType($this->node->v); }
        if (! is_null($this->node?->v)) { dumpType($this->node->v); }
        if (is_int($this->node?->v)) { dumpType($this->node->v); }
        if ($this->node?->v > 3) { dumpType($this->node->v); }
        if ($this->node?->next?->v !== null) { dumpType($this->node->next->v); dumpType($this->node); }
    }
    public function e(N $n, ?int $l, ?string $t): void {
        if (! is_null($n->v ?? null)) { dumpType($n->v); }
        if (is_null($l ?? null)) { return; }
        dumpType($l);
        if (is_string($t ?? null)) { dumpType($t); }
        if (is_string($t ?? 'a')) { dumpType($t); }
        if (! is_string($t ?? 'a')) { dumpType($t); } else { dumpType($t); }
        if (! is_null($t ?? 'a')) { dumpType($t); }
        if (is_null($t ?? 'a')) { dumpType($t); }
    }
    public function f(N $n, ?int $l, ?string $t): void {
        $null = is_null($n->v);
        if (! $null) { dumpType($n->v); }
        $null2 = $n->v === null;
        if (! $null2) { dumpType($n->v); }
        $null3 = is_null($l);
        if (! $null3) { dumpType($l); }
        $has = isset($n->v);
        if ($has) { dumpType($n->v); }
        $str = is_string($n->s);
        if ($str) { dumpType($n->s); }
        $str2 = $n->s !== null && $n->s !== '';
        if ($str2) { dumpType($n->s); }
    }
    public function g(N $n, ?int $l, ?string $t): void {
        if (($n->v ?? 0) > 0) { dumpType($n->v); }
        if (($l ?? 0) > 0) { dumpType($l); }
        if (0 < ($l ?? 0)) { dumpType($l); }
        if (($l ?? 0) >= 5) { dumpType($l); }
        if (($l ?? 9) >= 5) { dumpType($l); } else { dumpType($l); }
        if (($l ?? 0) < 5) { dumpType($l); } else { dumpType($l); }
        if (($l ?? 0) === 5) { dumpType($l); }
        if (($t ?? '') !== '') { dumpType($t); }
        if (($t ?? '') != '') { dumpType($t); }
        if ($t ?? '') { dumpType($t); }
        if (strlen($t ?? '') > 0) { dumpType($t); }
        if (! empty($n->v)) { dumpType($n->v); }
        $n->v ??= 4; dumpType($n->v);
        $n->s = $n->s ?? 'a'; dumpType($n->s);
        $n->next ??= new N(); dumpType($n->next); dumpType($n->next->v);
    }
}
