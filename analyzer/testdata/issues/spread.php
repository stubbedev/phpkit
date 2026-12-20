<?php

namespace App\Spread;

final class Target
{
    public function pair(int $count, string $label): string
    {
        return $label . $count;
    }

    public function many(int ...$counts): int
    {
        return array_sum($counts);
    }

    /** @param list<string> $labels */
    public function listed(array $labels): string
    {
        return $this->pair(...$labels);
    }

    /** @param array{count: int, label: int} $named */
    public function named(array $named): string
    {
        return $this->pair(...$named);
    }

    public function constant(): string
    {
        return $this->pair(...[1, 2]);
    }

    /** @param list<int> $counts */
    public function variadic(array $counts): int
    {
        return $this->many(1, ...$counts) + $this->many(...['a']);
    }

    /** @param list<int> $counts */
    public function fitting(array $counts): string
    {
        return $this->pair(...[1, 'a']) . $this->many(...$counts);
    }
}
