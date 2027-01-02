<?php
namespace Agreed\Closurewrites;
use function Agreed\shown;
class Runner { public function each(callable $do): void { $do(1); } }
class Counted {
    /** @var list<int> */
    private array $seen = [];
    /** @var list<int> */
    private array $kept = [];
    private int $size = 0;
    public function gathered(Runner $runner): void {
        $this->seen = $this->kept = [];
        $this->size = 0;
        $runner->each(function (int $x): void { $this->seen[] = $x; $this->size = $x; });
        foreach ($this->seen as $one) { echo $one; }
        shown($this->size);
        shown($this->kept);
    }
    private function add(int $x): void { $this->seen[] = $x; }
    public function called(Runner $runner): void {
        $this->seen = [];
        $runner->each(function (int $x): void { $this->add($x); });
        foreach ($this->seen as $one) { echo $one; }
    }
    public function short(Runner $runner): void {
        $this->seen = [];
        $runner->each(fn (int $x) => $this->seen[] = $x);
        foreach ($this->seen as $one) { echo $one; }
    }
    public function apart(Runner $runner, self $other): void {
        $this->seen = [];
        $runner->each(static function (int $x) use ($other): void { $other->seen[] = $x; });
        shown($this->size);
    }
}
