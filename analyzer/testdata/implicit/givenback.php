<?php
namespace GivenBack;
class Pool {
    /** @var array<string, mixed> */
    private array $made = [];
    /** @var array<string, list<int>> */
    private array $typed = [];
    public mixed $last = null;
    /** @param list<callable> $all */
    public function each(string $n, array $all): void {
        $this->made[$n] = [];
        foreach ($all as $give) {
            $this->made[$n][] = 1;
            $give();
        }
    }
    public function append(string $n, callable $give): void {
        $this->made[$n] = [];
        $this->typed[$n] = [];
        $give();
        $this->made[$n][] = 1;
        $this->typed[$n][] = 1;
    }
    public function number(callable $give): int {
        $this->last = 5;
        $give();
        return $this->last;
    }
    public function named(callable $give): int {
        $this->made['x'] = 5;
        $give();
        return $this->made['x'];
    }
    public function tested(callable $give): void {
        $this->last = [];
        $give();
        foreach ($this->last as $item) {
            var_dump($item);
        }
        if ($this->last === []) {
            echo 2;
        }
        $this->last = null;
        $give();
        if ($this->last === null) {
            echo 3;
        }
        $this->last = 5;
        $give();
        if (is_string($this->last)) {
            echo strlen($this->last);
        }
    }
    public function before(string $n): void { $this->made[$n][] = 1; }
    public function total(): int { return count($this->typed); }
}
$pool = new Pool();
$pool->tested(function () use ($pool): void { $pool->last = is_array($pool->last) ? [1] : 'text'; });
