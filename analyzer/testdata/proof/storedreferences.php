<?php
namespace StoredReferences;
final class Bus
{
    /** @var array<mixed> */
    private array $all = [];
    private mixed $one = null;
    /** @param array<mixed> $values */
    public function store(array $values): void { $this->all = $values; }
    public function keep(mixed &$v): void { $this->one = &$v; }
    public function fire(): void { $this->all[0] = 'x'; $this->one = 'x'; }
    public function first(mixed &$v): void { $v = 1; $this->keep($v); }
    public function other(mixed &$v): void { $w = 1; $v = &$w; $this->keep($v); }
}
function item(Bus $bus): int { $a = [1]; $bus->store([&$a[0]]); $a[0] = 2; $bus->fire(); return $a[0]; }
function nested(Bus $bus): int { $a = 1; $bus->store([[&$a]]); $a = 2; $bus->fire(); return $a; }
function first(Bus $bus): int { $a = 1; $bus->first($a); $a = 2; $bus->fire(); return $a; }
function other(Bus $bus): int { $a = 1; $bus->other($a); $a = 2; $bus->fire(); return $a; }
function counted(): int { $a = 1; echo count([&$a]); $a = 2; return $a; }
function byValue(Bus $bus): int { $a = 1; $bus->store([$a]); $a = 2; $bus->fire(); return $a; }
function dumped(): int { $a = 1; $f = [&$a]; $a = 2; return $a; }
