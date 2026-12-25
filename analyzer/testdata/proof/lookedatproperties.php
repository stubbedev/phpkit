<?php
namespace LookedAtProperties;
/** @return \Generator<int, int> */
function numbers(): \Generator { yield 1; }
/** @param \Generator<int, int> $g */
function named(\Generator $g): string { return get_class($g); }
/** @param \Generator<int, int> $g */
function drained(\Generator $g): int { return iterator_count($g); }
final class Looks
{
    /** @var \Generator<int, int> */
    private \Generator $g;
    /** @param \Generator<int, int> $g */
    public function __construct(\Generator $g) { $this->g = $g; }
    public function name(): string { return named($this->g) . $this->own($this->g) . self::fixed($this->g); }
    /** @param \Generator<int, int> $g */
    private function own(\Generator $g): string { return get_class($g); }
    /** @param \Generator<int, int> $g */
    private static function fixed(\Generator $g): string { return get_class($g); }
}
final class Drains
{
    /** @var \Generator<int, int> */
    private \Generator $g;
    /** @param \Generator<int, int> $g */
    public function __construct(\Generator $g) { $this->g = $g; }
    public function sum(): int { return drained($this->g); }
}
final class DrainsOwn
{
    /** @var \Generator<int, int> */
    private \Generator $g;
    /** @param \Generator<int, int> $g */
    public function __construct(\Generator $g) { $this->g = $g; }
    public function sum(): int { return $this->own($this->g); }
    /** @param \Generator<int, int> $g */
    private function own(\Generator $g): int { return iterator_count($g); }
}
function looked(): void { $g = numbers(); $l = new Looks($g); echo $l->name(); foreach ($g as $x) { echo $x; } }
function drainedThere(): void { $g = numbers(); $l = new Drains($g); echo $l->sum(); foreach ($g as $x) { echo $x; } }
function drainedOwn(): void { $g = numbers(); $l = new DrainsOwn($g); echo $l->sum(); foreach ($g as $x) { echo $x; } }
